package entities

type Persona struct {
	Nombre string
	Apellido string
	Edad   int
}

func (p Persona) Saludar() string {
	return "Hola, mi nombre es " + p.Nombre + " " + p.Apellido
}

func (p *Persona) CumplirAnios() {
	p.Edad += 1
}