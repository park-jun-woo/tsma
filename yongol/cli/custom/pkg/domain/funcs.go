//ff:type feature=gate type=model
//ff:what TANGO bindings for the tsma submission gate
package domain

import "github.com/toulminhq/toulmin/go/pkg/toulmin"

var Funcs = toulmin.Registry{
	"Bind": {Fn: Bind, Usage: `
out:
  def: any
  opts: any
`},
	"Violated": {Fn: Violated, Usage: `
in:
  id: string
  gate: any
`},
	"Verdict": {Fn: Verdict, Usage: `
in:
  gate: any
  result: any
out:
  verdict: any
`},
}
