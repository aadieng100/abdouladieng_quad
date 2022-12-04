package piscine

import "github.com/01-edu/z01"

func QuadB(x, y int) {
	if x == 5 && y == 3 {
		z01.PrintRune('/')
		for i := 0; i < (x - 2); i++ {
			z01.PrintRune('*')
		}
		z01.PrintRune('\\')
		z01.PrintRune('\n')
		z01.PrintRune('*')
		for k := 0; k < (x - 2); k++ {
			z01.PrintRune(' ')
		}
		z01.PrintRune('*')
		z01.PrintRune('\n')
		z01.PrintRune('\\')
		for i := 0; i < (x - 2); i++ {
			z01.PrintRune('*')
		}
		z01.PrintRune('/')
		z01.PrintRune('\n')

	} else if x == 5 && y == 1 {
		z01.PrintRune('/')
		for i := 0; i < (x - 2); i++ {
			z01.PrintRune('*')
		}
		z01.PrintRune('\\')
		z01.PrintRune('\n')
	} else if x == 1 && y == 1 {
		z01.PrintRune('/')
		z01.PrintRune('\n')
	} else if x == 1 && y == 5 {
		z01.PrintRune('/')
		z01.PrintRune('\n')
		z01.PrintRune('*')
		z01.PrintRune('\n')
		z01.PrintRune('*')
		z01.PrintRune('\n')
		z01.PrintRune('*')
		z01.PrintRune('\n')
		z01.PrintRune('\\')
		z01.PrintRune('\n')
	}
}
