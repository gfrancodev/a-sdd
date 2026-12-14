package queryengine

import (
	"context"
	"fmt"
	"testing"
)

func TestProbe(t *testing.T) {
	for _, expression := range []string{
		`//task[@status = $status]`,
		`doc('file:///etc/passwd')`,
		`fn:doc('x')`,
		`Q{http://www.w3.org/2005/xpath-functions}doc('x')`,
		`'x' => doc()`,
		`let $f := doc#1 return $f('x')`,
		`function-lookup(xs:QName('fn:doc'), 1)('x')`,
		`for $task in //task return $task/@id`,
		`//task[@id = $task-id]/write-scope/path`,
		`count(//task) + math:pi()`,
		`ext:run('x')`,
		`unknown-function(1)`,
		`path(/*)`,
		`//task ! path(.)`,
		`string-join(//a, ',')`,
		`//*[`,
	} {
		profile, err := NewHeliumExpressionInspector().Inspect(context.Background(), expression)
		fmt.Printf("%-60s => %+v err=%v\n", expression, profile, err)
	}
}
