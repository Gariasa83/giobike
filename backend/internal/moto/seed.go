package moto

// Seed devuelve las motos de ejemplo con las que arranca el catálogo.
func Seed() []Moto {
	return []Moto{
		{
			Brand: "Yamaha", Model: "MT-07", Category: "Naked",
			Displacement: 689, Cylinders: 2, Year: 2021, PowerHP: 73.7, PriceUSD: 9274,
			Description: "Naked bicilíndrica ligera y ágil, pensada para ciudad y carretera.",
		},
		{
			Brand: "Kawasaki", Model: "Ninja 400", Category: "Deportiva",
			Displacement: 399, Cylinders: 2, Year: 2021, PowerHP: 47.6, PriceUSD: 5399,
			Description: "Deportiva de entrada, fácil de manejar y con buena aerodinámica.",
		},
		{
			Brand: "Honda", Model: "CB650R", Category: "Naked",
			Displacement: 649, Cylinders: 4, Year: 2021, PowerHP: 94.2, PriceUSD: 8999,
			Description: "Naked de cuatro cilindros con estilo neo retro y motor suave.",
		},
	}
}
