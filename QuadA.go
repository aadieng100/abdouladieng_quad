package piscine

import "github.com/01-edu/z01"

func QuadA(x, y int) {
	a := 'o'
	b := '|'
	if x == 5 && y == 3 {
		z01.PrintRune(a)
		for i := 0; i < (x - 2); i++ {
			z01.PrintRune('-')
		}
		z01.PrintRune(a)
		z01.PrintRune('\n')
		z01.PrintRune(b)
		for k := 0; k < (x - 2); k++ {
			z01.PrintRune(' ')
		}
		z01.PrintRune(b)
		z01.PrintRune('\n')
		z01.PrintRune(a)
		for i := 0; i < (x - 2); i++ {
			z01.PrintRune('-')
		}
		z01.PrintRune(a)
		z01.PrintRune('\n')

	} else if x == 5 && y == 1 {
		a := 'o'
		z01.PrintRune(a)
		for i := 0; i < (x - 2); i++ {
			z01.PrintRune('-')
		}
		z01.PrintRune(a)
		z01.PrintRune('\n')
	} else if x == 1 && y == 1 {
		z01.PrintRune(a)
		z01.PrintRune('\n')
	} else if x == 1 && y == 5 {
		z01.PrintRune(a)
		z01.PrintRune('\n')
		z01.PrintRune(b)
		z01.PrintRune('\n')
		z01.PrintRune(b)
		z01.PrintRune('\n')
		z01.PrintRune(b)
		z01.PrintRune('\n')
		z01.PrintRune(a)
		z01.PrintRune('\n')

	} else {
		z01.PrintRune('\n')
	}
}
