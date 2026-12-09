module github.com/sollniss/presentations/20261209_golang.tokyo.45

go 1.27.0

replace (
	github.com/sollniss/dokime => ../../dokime
	github.com/sollniss/dokime/examples => ../../dokime/examples
	github.com/sollniss/dokime/x => ../../dokime/x
	github.com/sollniss/dokime/x/fake => ../../dokime/x/fake
	github.com/sollniss/dokime/x/grpcenv => ../../dokime/x/grpcenv
	github.com/sollniss/dokime/x/htmlq => ../../dokime/x/htmlq
	github.com/sollniss/dokime/x/httpexpect => ../../dokime/x/httpexpect
	github.com/sollniss/dokime/x/jsonq => ../../dokime/x/jsonq
	github.com/sollniss/dokime/x/mailenv => ../../dokime/x/mailenv
	github.com/sollniss/dokime/x/websocket => ../../dokime/x/websocket
)

require (
	github.com/sollniss/dokime v0.0.0
	github.com/sollniss/dokime/examples v0.0.0-00010101000000-000000000000
	github.com/sollniss/dokime/x/htmlq v0.0.0-00010101000000-000000000000
	github.com/sollniss/dokime/x/jsonq v0.0.0-00010101000000-000000000000
	github.com/sollniss/dokime/x/mailenv v0.0.0-00010101000000-000000000000
	github.com/sollniss/prettygo v0.0.0-20251209153051-ee592e186f4f
	golang.org/x/tools v0.44.0
)

require (
	github.com/PuerkitoBio/goquery v1.12.0 // indirect
	github.com/andybalholm/cascadia v1.3.3 // indirect
	github.com/dustin/go-humanize v1.0.1 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	github.com/ncruces/go-strftime v1.0.0 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	github.com/tidwall/gjson v1.19.0 // indirect
	github.com/tidwall/match v1.1.1 // indirect
	github.com/tidwall/pretty v1.2.1 // indirect
	golang.org/x/mod v0.35.0 // indirect
	golang.org/x/net v0.55.0 // indirect
	golang.org/x/sync v0.20.0 // indirect
	golang.org/x/sys v0.45.0 // indirect
	golang.org/x/text v0.37.0 // indirect
	modernc.org/libc v1.72.0 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.11.0 // indirect
	modernc.org/sqlite v1.50.0 // indirect
)
