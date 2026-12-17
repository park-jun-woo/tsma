module github.com/park-jun-woo/tsma

go 1.27.4

require (
	github.com/park-jun-woo/reins v0.3.1
	github.com/toulminhq/toulmin/go v0.10.1-0.20261214151855-84f7dc320058
)

require go.yaml.in/yaml/v3 v3.0.6 // indirect

replace github.com/park-jun-woo/reins => ../reins

replace github.com/toulminhq/toulmin/go => ../../toulminhq/toulmin/go
