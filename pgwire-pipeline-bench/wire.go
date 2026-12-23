package main

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"time"
)

type pgError struct {
	Code    string
	Message string
}

func (e *pgError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("pg error (%s): %s", e.Code, e.Message)
	}
	return fmt.Sprintf("pg error: %s", e.Message)
}

func isConflict40001(err error) bool {
	if err == nil {
		return false
	}
	var pe *pgError
	if errors.As(err, &pe) {
		if pe.Code == "40001" {
			return true
		}
		if pe.Code != "" {
			return false
		}
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "40001") ||
		strings.Contains(msg, "serialization failure") ||
		strings.Contains(msg, "could not serialize")
}

func isBackpressureErr(err error) bool {
	if err == nil {
		return false
	}
	var pe *pgError
	if errors.As(err, &pe) && pe.Code == "XX000" {
		msg := strings.ToLower(pe.Message)
		if strings.Contains(msg, "immutable memtable capacity exhausted") ||
			strings.Contains(msg, "backpressure") ||
			strings.Contains(msg, "memtable") {
			return true
		}
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "immutable memtable capacity exhausted")
}

func parsePGError(body []byte) *pgError {
	pe := &pgError{}
	i := 0
	for i < len(body) && body[i] != 0 {
		t := body[i]
		i++
		end := i
		for end < len(body) && body[end] != 0 {
			end++
		}
		val := string(body[i:end])
		switch t {
		case 'C':
			pe.Code = val
		case 'M':
			pe.Message = val
		}
		i = end + 1
	}
	if pe.Message == "" {
		pe.Message = string(body)
	}
	return pe
}

// Minimal PostgreSQL wire protocol v3 client (trust/no-auth or passwordless local)
// supporting both simple query ('Q') and extended-query pipelining ('P'/'B'/'E'/'S').
type pgConn struct {
	conn     net.Conn
	br       *bufio.Reader
	bw       *bufio.Writer
	broken   bool
	prepared bool
}

func dialPG(addr, user, db string) (*pgConn, error) {
	conn, err := net.DialTimeout("tcp", addr, 10*time.Second)
	if err != nil {
		return nil, err
	}
	c := &pgConn{
		conn: conn,
		br:   bufio.NewReaderSize(conn, 128*1024),
		bw:   bufio.NewWriterSize(conn, 128*1024),
	}
	if err := c.startup(user, db); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return c, nil
}

func (c *pgConn) close() {
	if !c.broken {
		_ = c.conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
		_, _ = c.conn.Write([]byte{'X', 0, 0, 0, 4})
	}
	c.broken = true
	_ = c.conn.Close()
}

func (c *pgConn) failIO(err error) error {
	c.broken = true
	_ = c.conn.Close()
	return err
}

func (c *pgConn) readMsg() (byte, []byte, error) {
	var hdr [5]byte
	if _, err := io.ReadFull(c.br, hdr[:]); err != nil {
		return 0, nil, err
	}
	msgType := hdr[0]
	length := int(binary.BigEndian.Uint32(hdr[1:5]))
	if length < 4 {
		return 0, nil, fmt.Errorf("invalid pg msg length %d", length)
	}
	body := make([]byte, length-4)
	if len(body) > 0 {
		if _, err := io.ReadFull(c.br, body); err != nil {
			return 0, nil, err
		}
	}
	return msgType, body, nil
}

func (c *pgConn) startup(user, db string) error {
	_ = c.conn.SetDeadline(time.Now().Add(10 * time.Second))
	defer c.conn.SetDeadline(time.Time{})
	var payload []byte
	var ver [4]byte
	binary.BigEndian.PutUint32(ver[:], 196608) // v3.0
	payload = append(payload, ver[:]...)
	payload = append(payload, "user\x00"...)
	payload = append(payload, user...)
	payload = append(payload, 0)
	payload = append(payload, "database\x00"...)
	payload = append(payload, db...)
	payload = append(payload, 0, 0)

	var frame [4]byte
	binary.BigEndian.PutUint32(frame[:], uint32(4+len(payload)))
	if _, err := c.conn.Write(append(frame[:], payload...)); err != nil {
		return err
	}
	for {
		mt, body, err := c.readMsg()
		if err != nil {
			return err
		}
		switch mt {
		case 'R':
			if len(body) >= 4 {
				authType := binary.BigEndian.Uint32(body[:4])
				if authType == 0 {
					continue
				}
				return fmt.Errorf("unsupported auth type %d", authType)
			}
		case 'Z':
			return nil
		case 'E':
			return fmt.Errorf("startup error: %w", parsePGError(body))
		default:
			// Ignore S, K, N, etc.
		}
	}
}

func isServerPGError(err error) bool {
	var pe *pgError
	return errors.As(err, &pe)
}

func hasCommitTag(tags []string) bool {
	for _, tag := range tags {
		if strings.EqualFold(strings.TrimSpace(tag), "COMMIT") {
			return true
		}
	}
	return false
}

func parseUpdateTagCount(tags []string) (uint64, bool) {
	for _, tag := range tags {
		fields := strings.Fields(tag)
		if len(fields) == 2 && strings.EqualFold(fields[0], "UPDATE") {
			n, err := strconv.ParseUint(fields[1], 10, 64)
			if err == nil {
				return n, true
			}
		}
	}
	return 0, false
}

type queryResult struct {
	rows    [][]string
	tags    []string
	txState byte
}

func (c *pgConn) query(sql string) ([][]string, error) {
	qr, err := c.queryDetailed(sql)
	return qr.rows, err
}

func (c *pgConn) queryDetailed(sql string) (queryResult, error) {
	if c.broken {
		return queryResult{}, fmt.Errorf("connection closed after prior wire error")
	}
	_ = c.conn.SetDeadline(time.Now().Add(30 * time.Second))
	defer c.conn.SetDeadline(time.Time{})
	length := uint32(4 + len(sql) + 1)
	buf := make([]byte, 1+length)
	buf[0] = 'Q'
	binary.BigEndian.PutUint32(buf[1:5], length)
	copy(buf[5:], sql)
	buf[len(buf)-1] = 0
	if _, err := c.conn.Write(buf); err != nil {
		return queryResult{}, c.failIO(err)
	}

	var qr queryResult
	var firstErr error
	for {
		mt, body, err := c.readMsg()
		if err != nil {
			_ = c.failIO(err)
			if firstErr != nil {
				return qr, firstErr
			}
			return qr, err
		}
		switch mt {
		case 'D':
			qr.rows = append(qr.rows, decodeDataRow(body))
		case 'C':
			qr.tags = append(qr.tags, strings.TrimRight(string(body), "\x00"))
		case 'E':
			if firstErr == nil {
				firstErr = parsePGError(body)
			}
		case 'Z':
			if len(body) > 0 {
				qr.txState = body[0]
			}
			return qr, firstErr
		default:
			// Ignore T, N, I, etc.
		}
	}
}

func decodeDataRow(body []byte) []string {
	if len(body) < 2 {
		return nil
	}
	ncols := int(binary.BigEndian.Uint16(body[:2]))
	row := make([]string, ncols)
	off := 2
	for col := 0; col < ncols; col++ {
		if off+4 > len(body) {
			break
		}
		flen := int(int32(binary.BigEndian.Uint32(body[off : off+4])))
		off += 4
		if flen >= 0 && off+flen <= len(body) {
			row[col] = string(body[off : off+flen])
			off += flen
		}
	}
	return row
}

func (c *pgConn) writeMsg(msgType byte, payload []byte) error {
	var hdr [5]byte
	hdr[0] = msgType
	binary.BigEndian.PutUint32(hdr[1:5], uint32(4+len(payload)))
	if _, err := c.bw.Write(hdr[:]); err != nil {
		return err
	}
	if len(payload) > 0 {
		if _, err := c.bw.Write(payload); err != nil {
			return err
		}
	}
	return nil
}

// writeParse buffers a Parse ('P') message using inferred parameter OIDs.
func (c *pgConn) writeParse(stmtName, sql string) error {
	payload := make([]byte, 0, len(stmtName)+len(sql)+4)
	payload = append(payload, stmtName...)
	payload = append(payload, 0)
	payload = append(payload, sql...)
	payload = append(payload, 0)
	// num param OIDs = 0 (let server infer)
	payload = append(payload, 0, 0)
	return c.writeMsg('P', payload)
}

// writeBind buffers a Bind ('B') message with text-format parameters and text-format results.
func (c *pgConn) writeBind(portalName, stmtName string, params []string) error {
	payload := make([]byte, 0, len(portalName)+len(stmtName)+16+len(params)*12)
	payload = append(payload, portalName...)
	payload = append(payload, 0)
	payload = append(payload, stmtName...)
	payload = append(payload, 0)
	// param format codes count = 0 (all text)
	payload = append(payload, 0, 0)
	// param values count
	var nbuf [2]byte
	binary.BigEndian.PutUint16(nbuf[:], uint16(len(params)))
	payload = append(payload, nbuf[:]...)
	var lbuf [4]byte
	for _, p := range params {
		binary.BigEndian.PutUint32(lbuf[:], uint32(len(p)))
		payload = append(payload, lbuf[:]...)
		payload = append(payload, p...)
	}
	// result format codes count = 0 (all text)
	payload = append(payload, 0, 0)
	return c.writeMsg('B', payload)
}

// writeExecute buffers an Execute ('E') message. maxRows=0 means unlimited.
func (c *pgConn) writeExecute(portalName string, maxRows int32) error {
	payload := make([]byte, 0, len(portalName)+5)
	payload = append(payload, portalName...)
	payload = append(payload, 0)
	var rbuf [4]byte
	binary.BigEndian.PutUint32(rbuf[:], uint32(maxRows))
	payload = append(payload, rbuf[:]...)
	return c.writeMsg('E', payload)
}

// writeSync buffers a Sync ('S') message.
func (c *pgConn) writeSync() error {
	return c.writeMsg('S', nil)
}

type syncResult struct {
	results [][][]string
	tags    []string
	txState byte
}

// flushSync flushes buffered extended-query messages and reads all responses up to ReadyForQuery ('Z').
// It returns one [][]string slice per executed command that emitted DataRow messages (or CommandComplete).
func (c *pgConn) flushSync() ([][][]string, error) {
	sr, err := c.flushSyncDetailed()
	return sr.results, err
}

// flushSyncDetailed flushes buffered extended-query messages and returns row sets, command tags,
// and the ReadyForQuery ('Z') transaction status byte ('I', 'T', or 'E').
func (c *pgConn) flushSyncDetailed() (syncResult, error) {
	if c.broken {
		return syncResult{}, fmt.Errorf("connection closed after prior wire error")
	}
	_ = c.conn.SetDeadline(time.Now().Add(30 * time.Second))
	defer c.conn.SetDeadline(time.Time{})

	if err := c.bw.Flush(); err != nil {
		return syncResult{}, c.failIO(err)
	}

	var sr syncResult
	var cur [][]string
	var firstErr error
	for {
		mt, body, err := c.readMsg()
		if err != nil {
			return sr, c.failIO(err)
		}
		switch mt {
		case 'D':
			cur = append(cur, decodeDataRow(body))
		case 'C':
			tag := strings.TrimRight(string(body), "\x00")
			sr.tags = append(sr.tags, tag)
			sr.results = append(sr.results, cur)
			cur = nil
		case 'I':
			sr.tags = append(sr.tags, "")
			sr.results = append(sr.results, cur)
			cur = nil
		case 'E':
			if firstErr == nil {
				firstErr = parsePGError(body)
			}
			cur = nil
		case 'Z':
			if len(body) > 0 {
				sr.txState = body[0]
			}
			return sr, firstErr
		default:
			// Ignore '1' (ParseComplete), '2' (BindComplete), '3' (CloseComplete), 'T', 'n', 'N', 's'.
		}
	}
}
