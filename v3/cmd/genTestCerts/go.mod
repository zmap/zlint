module github.com/zmap/zlint/v3/cmd/genTestCerts

go 1.27.0

replace github.com/zmap/zlint/v3 => ../../

require (
	github.com/zmap/zcrypto v0.0.0-20270101053410-24d1b5b0581f
	github.com/zmap/zlint/v3 v3.7.4
)

require (
	github.com/weppos/publicsuffix-go v0.50.5-0.20261229162853-c1621e66e4ee // indirect
	golang.org/x/crypto v0.59.0 // indirect
	golang.org/x/net v0.63.0 // indirect
	golang.org/x/text v0.44.0 // indirect
)
