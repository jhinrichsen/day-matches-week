package dayequalsweek

import "fmt"

func ExampleA() {
	fmt.Println("A(2026) =", A(2026))
	fmt.Println("A(Normalize(401)) =", A(Normalize(401)))
	fmt.Println("Normalize(-1) =", Normalize(-1))
	// Output:
	// A(2026) = 7
	// A(Normalize(401)) = 9
	// Normalize(-1) = 399
}
