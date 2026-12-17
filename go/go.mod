module github.com/toulminhq/tangocore/go

go 1.27.4

require (
	github.com/geul-org/gogeul v0.0.0-20261030172829-fa01bc88711c
	github.com/toulminhq/tangostd/go v0.0.0-20261214164259-c3915d0a2f56
	github.com/toulminhq/toulmin/go v0.10.1-0.20261214151855-84f7dc320058
	go.yaml.in/yaml/v3 v3.0.6
)

replace github.com/toulminhq/toulmin/go => ../../toulmin/go

replace github.com/toulminhq/tangostd/go => ../../tangostd/go
