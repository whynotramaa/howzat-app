package demo

import "math/rand/v2"

var firstNames = []string{
	"Aarav", "Aditi", "Advait", "Ananya", "Arjun", "Avni", "Dev", "Diya", "Farhan", "Gauri", "Harsh", "Ishaan", "Isha", "Jatin", "Kabir", "Kavya", "Kiran", "Krish", "Lakshmi", "Manav",
	"Meera", "Mihir", "Naina", "Neel", "Nikhil", "Nisha", "Ojas", "Pari", "Pranav", "Priya", "Rahul", "Reyansh", "Riya", "Rohan", "Saanvi", "Sahil", "Sara", "Shaurya", "Tara", "Veer",
}

var lastNames = []string{
	"Bhat", "Chopra", "D'Souza", "Desai", "Fernandes", "Ghosh", "Iyer", "Jain", "Joshi", "Kamat", "Khan", "Kulkarni", "Mehta", "Menon", "Naik", "Nair", "Patil", "Pillai", "Rane", "Rao",
	"Reddy", "Saxena", "Sethi", "Shaikh", "Sharma", "Shetty", "Singh", "Thomas", "Varma", "Yadav",
}

type register struct {
	rng  *rand.Rand
	used map[string]bool
}

func (r *register) name() string {
	for {
		name := firstNames[r.rng.IntN(len(firstNames))] + " " + lastNames[r.rng.IntN(len(lastNames))]
		if !r.used[name] {
			r.used[name] = true
			return name
		}
	}
}
