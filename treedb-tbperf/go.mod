module treedb-tbperf

go 1.26.0

require treedb.dev v0.0.0

// Local sibling checkout pinned for benchmark reproducibility:
//   git -C ../../treedb checkout 21869ef15b69201b4fa23d22e9d5d94c86a7d88e
replace treedb.dev => ../../treedb
