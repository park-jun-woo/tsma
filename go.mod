module github.com/park-jun-woo/tsma

go 1.27.5

require (
	github.com/park-jun-woo/reins v0.3.1
	github.com/tangine/tangine/go v1.0.2
	github.com/tangine/tangstd/go v1.0.2
)

require go.yaml.in/yaml/v3 v3.0.6 // indirect

replace github.com/park-jun-woo/reins => ../reins

replace github.com/tangine/tangine/go => ../../tangine/tangine/go
