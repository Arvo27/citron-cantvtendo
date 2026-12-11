module smashnet

go 1.24

require (
	github.com/PretendoNetwork/nex-go/v2 v2.3.1
	github.com/PretendoNetwork/nex-protocols-go/v2 v2.3.8
	github.com/PretendoNetwork/plogger-go v1.0.4
)

require (
	github.com/beorn7/perks v1.0.1 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/dolthub/maphash v0.1.0 // indirect
	github.com/fatih/color v1.18.0 // indirect
	github.com/jwalton/go-supportscolor v1.2.0 // indirect
	github.com/klauspost/compress v1.18.0 // indirect
	github.com/lxzan/gws v1.8.8 // indirect
	github.com/mattn/go-colorable v0.1.14 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	github.com/munnerz/goautoneg v0.0.0-20191010083416-a7dc8b61c822 // indirect
	github.com/prometheus/client_golang v1.23.2 // indirect
	github.com/prometheus/client_model v0.6.2 // indirect
	github.com/prometheus/common v0.66.1 // indirect
	github.com/prometheus/procfs v0.16.1 // indirect
	github.com/rasky/go-lzo v0.0.0-20200203143853-96a758eda86e // indirect
	github.com/superwhiskers/crunch/v3 v3.5.7 // indirect
	go.yaml.in/yaml/v2 v2.4.2 // indirect
	golang.org/x/exp v0.0.0-20250106191152-7588d65b2ba8 // indirect
	golang.org/x/mod v0.22.0 // indirect
	golang.org/x/sys v0.35.0 // indirect
	golang.org/x/term v0.28.0 // indirect
	google.golang.org/protobuf v1.36.8 // indirect
)

replace github.com/PretendoNetwork/nex-go/v2 => ../deps/nex-go

replace github.com/PretendoNetwork/nex-protocols-go/v2 => ../deps/nex-protocols-go

replace golang.org/x/sys => ../deps/x/sys

replace golang.org/x/mod => ../deps/x/mod

replace golang.org/x/term => ../deps/x/term

replace golang.org/x/exp => ../deps/x/exp

replace google.golang.org/protobuf => ../deps/x/protobuf

replace gopkg.in/yaml.v3 => ../deps/x/yamlv3

replace go.yaml.in/yaml/v2 => ../deps/x/yamlv2

replace gopkg.in/check.v1 => ../deps/x/checkv1

replace go.uber.org/goleak => ../deps/x/goleak
