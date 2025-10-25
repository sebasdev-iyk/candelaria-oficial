CREATE DATABASE candelaria_entradas;

\c candelaria_entradas 


CREATE USER candelaria_entradas WITH PASSWORD 'candelaria_entradas';

GRANT ALL PRIVILEGES ON DATABASE candelaria_entradas TO candelaria_entradas;
GRANT ALL ON SCHEMA public TO candelaria_entradas;

CREATE TABLE IF NOT EXISTS usuarios (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    full_name VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS eventos (
    id SERIAL PRIMARY KEY,
    nombre_evento VARCHAR(255) NOT NULL DEFAULT 'Festividad de la Candelaria',
    fecha_evento DATE NOT NULL
);

CREATE TABLE IF NOT EXISTS tipos_entrada (
    id SERIAL PRIMARY KEY,
    zona VARCHAR(50) NOT NULL,
    precio DECIMAL(10, 2) NOT NULL, -- Usamos DECIMAL para manejar moneda (S/)
    stock_inicial INT DEFAULT 100, -- Stock inicial, como mencionaste
    stock_actual INT NOT NULL DEFAULT 100 -- Stock actual, se irá restando con cada venta
);

CREATE TABLE IF NOT EXISTS ventas (
    id_venta SERIAL PRIMARY KEY,
    id_tipo_entrada INT NOT NULL,
    id_evento INT NOT NULL,
    fecha_venta TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    monto_pagado DECIMAL(10, 2) NOT NULL,
    user_id INT,
    FOREIGN KEY (id_tipo_entrada) REFERENCES tipos_entrada(id) ON DELETE RESTRICT,
    FOREIGN KEY (id_evento) REFERENCES eventos(id) ON DELETE RESTRICT,
    FOREIGN KEY (user_id) REFERENCES usuarios(id) ON DELETE SET NULL
);

-- Insertar las zonas y precios
INSERT INTO tipos_entrada (zona, precio, stock_inicial, stock_actual) VALUES
('SUR ZONA ALTA', 34.00, 100, 100),
('SUR ZONA BAJA', 22.00, 100, 100),
('ORIENTE ZONA ALTA', 45.00, 100, 100),
('ORIENTE ZONA BAJA', 34.00, 100, 100),
('OCCIDENTE ZONA ALTA', 56.00, 100, 100),
('OCCIDENTE ZONA BAJA', 34.00, 100, 100);

-- Insertar fechas de ejemplo para la festividad (ajusta las fechas según sea necesario)
-- Supongamos que la festividad es en febrero de 2024 (solo como ejemplo)
INSERT INTO eventos (fecha_evento) VALUES
('2024-02-02'), -- Ejemplo de fecha 1
('2024-02-03'); -- Ejemplo de fecha 2
-- Puedes agregar más fechas según las fechas reales de la festividad
--
-- -- Otorgar permisos al usuario sobre las tablas
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO candelaria_entradas;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO candelaria_entradas;
