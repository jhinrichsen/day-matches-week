package daymatchesweek

import "fmt"

func ExampleCount() {
	fmt.Println("Count(2026) =", Count(2026))
	fmt.Println("Count(Normalize(401)) =", Count(Normalize(401)))
	fmt.Println("Normalize(-1) =", Normalize(-1))
	// Output:
	// Count(2026) = 7
	// Count(Normalize(401)) = 9
	// Normalize(-1) = 399
}
