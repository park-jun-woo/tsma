module github.com/park-jun-woo/tsma

go 1.27.5

require (
	github.com/park-jun-woo/reins v0.3.1
	github.com/toulminhq/tangostd/go v0.0.0-20261221133041-d4e3961afee6
	github.com/toulminhq/toulmin/go v1.0.0
)

require go.yaml.in/yaml/v3 v3.0.6 // indirect

replace github.com/park-jun-woo/reins => ../reins

replace github.com/toulminhq/toulmin/go => ../../toulminhq/toulmin/go
