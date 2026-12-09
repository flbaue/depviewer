module example.com/shop/nested

go 1.26.0

// Not followed without --trust-project: the installed Go scans it and nothing is downloaded (FR-109).
toolchain go1.99.0

require example.com/util v0.0.0

replace example.com/util => ../../util
