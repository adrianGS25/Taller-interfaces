package main

import "fmt"

// Interfaz que define el comportamiento común de los productos
type InformacionProducto interface {
	MostrarInfo() string
}

// ProductoBase: base para todos los productos
type ProductoBase struct {
	ID       int
	Nombre   string
	Precio   float64
	Cantidad int
}

func (p ProductoBase) MostrarInfo() string {
	return fmt.Sprintf("ID: %d | Nombre: %s | Precio: $%.2f | Cantidad: %d",
		p.ID, p.Nombre, p.Precio, p.Cantidad)
}

// Electronico incrusta ProductoBase
type Electronico struct {
	ProductoBase
	GarantiaMeses int
}

func (e Electronico) MostrarInfo() string {
	return fmt.Sprintf("%s | Garantía: %d meses", e.ProductoBase.MostrarInfo(), e.GarantiaMeses)
}

// Alimento incrusta ProductoBase
type Alimento struct {
	ProductoBase
	FechaExpiracion string
}

func (a Alimento) MostrarInfo() string {
	return fmt.Sprintf("%s | Expira: %s", a.ProductoBase.MostrarInfo(), a.FechaExpiracion)
}

// Constructores
func NuevoProductoElectronico(id int, nombre string, precio float64, cantidad int, garantia int) Electronico {
	return Electronico{
		ProductoBase:  ProductoBase{ID: id, Nombre: nombre, Precio: precio, Cantidad: cantidad},
		GarantiaMeses: garantia,
	}
}

func NuevoProductoAlimento(id int, nombre string, precio float64, cantidad int, fechaExp string) Alimento {
	return Alimento{
		ProductoBase:    ProductoBase{ID: id, Nombre: nombre, Precio: precio, Cantidad: cantidad},
		FechaExpiracion: fechaExp,
	}
}

// Inventario gestiona los productos con un slice de la interfaz
type Inventario struct {
	productos []InformacionProducto
}

func (inv *Inventario) AgregarProducto(p InformacionProducto) {
	inv.productos = append(inv.productos, p)
}

func (inv *Inventario) ListarProductos() {
	for _, p := range inv.productos {
		fmt.Println(p.MostrarInfo())
	}
}

func main() {
	inventario := Inventario{}

	laptop := NuevoProductoElectronico(1, "Laptop", 850.50, 10, 24)
	leche := NuevoProductoAlimento(2, "Leche", 1.25, 50, "2026-12-15")

	inventario.AgregarProducto(laptop)
	inventario.AgregarProducto(leche)

	inventario.ListarProductos()
}
