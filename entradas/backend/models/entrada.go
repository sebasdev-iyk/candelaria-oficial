package models

type Evento struct {
	ID           int    `json:"id"`
	NombreEvento string `json:"nombre_evento"`
	FechaEvento  string `json:"fecha_evento"`
}

type TipoEntrada struct {
	ID           int     `json:"id"`
	Zona         string  `json:"zona"`
	Precio       float64 `json:"precio"`
	StockInicial int     `json:"stock_inicial"`
	StockActual  int     `json:"stock_actual"`
}

type Venta struct {
	ID             int     `json:"id_venta"`
	IDTipoEntrada  int     `json:"id_tipo_entrada"`
	IDEVENTO       int     `json:"id_evento"`
	FechaVenta     string  `json:"fecha_venta"`
	MontoPagado    float64 `json:"monto_pagado"`
}