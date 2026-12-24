module github.com/tangine/tangcore/go

go 1.27.5

require (
	github.com/geul-org/gogeul v0.0.0-20261030172829-fa01bc88711c
	github.com/tangine/tangast/go v1.0.2
	github.com/tangine/tangine/go v1.0.2
	github.com/tangine/tangstd/go v1.0.2
	go.yaml.in/yaml/v3 v3.0.6
)

replace github.com/tangine/tangine/go => ../../tangine/go

replace github.com/tangine/tangstd/go => ../../tangstd/go

replace github.com/tangine/tangast/go => ../../tangast/go
