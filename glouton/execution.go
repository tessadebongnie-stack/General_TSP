package glouton

import (
	"donnees"
	"fmt"
	"math"
)

func Glouton(){
		min := math.Inf(1)
	max := 0.0
	somme := 0.0
	nb := 0

	for pays1 := range donnees.Pays {
		for pays2 := range donnees.Pays {

			if pays1 >= pays2 {
				continue
			}

			d := Distance(pays1, pays2, donnees.Pays)

			if d < min {
				min = d
			}

			if d > max {
				max = d
			}

			somme += d
			nb++
		}
	}

	moyenne := somme / float64(nb)

	fmt.Println(min)
	fmt.Println(max)
	fmt.Println(moyenne)

	//trajet depuis fr en europe avec algo glouton
	europe := donnees.Europe()

	tour := Fonc_glouton("FR", europe)

	fmt.Println(tour)
	fmt.Println(Cout(tour, europe))

}