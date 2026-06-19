-- Infrastructure Monitoring Dashboard - Initial Schema
-- Run on external MySQL (Server 4)

CREATE DATABASE IF NOT EXISTS uas_arkam CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE uas_arkam;

CREATE TABLE IF NOT EXISTS categories (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS suppliers (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(150) NOT NULL,
    contact_email VARCHAR(150),
    phone VARCHAR(30),
    address TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS products (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(150) NOT NULL,
    sku VARCHAR(50) NOT NULL UNIQUE,
    category_id INT NOT NULL,
    supplier_id INT NOT NULL,
    price DECIMAL(12, 2) NOT NULL DEFAULT 0,
    stock INT NOT NULL DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE RESTRICT,
    FOREIGN KEY (supplier_id) REFERENCES suppliers(id) ON DELETE RESTRICT
);

CREATE TABLE IF NOT EXISTS transactions (
    id INT AUTO_INCREMENT PRIMARY KEY,
    product_id INT NOT NULL,
    qty INT NOT NULL,
    type ENUM('IN', 'OUT') NOT NULL,
    notes TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE RESTRICT
);

CREATE TABLE IF NOT EXISTS request_logs (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    endpoint VARCHAR(255) NOT NULL,
    method VARCHAR(10) NOT NULL,
    server_name VARCHAR(50) NOT NULL,
    response_time_ms INT NOT NULL,
    cache_status ENUM('HIT', 'MISS', 'NONE') NOT NULL DEFAULT 'NONE',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_request_logs_created_at (created_at),
    INDEX idx_request_logs_server (server_name)
);

-- Seed data
INSERT INTO categories (name, description) VALUES
('Electronics', 'Electronic devices and components'),
('Networking', 'Network equipment and accessories'),
('Storage', 'Storage devices and media');

INSERT INTO suppliers (name, contact_email, phone, address) VALUES
('TechSupply Co', 'sales@techsupply.com', '+62-21-5550101', 'Jakarta, Indonesia'),
('NetGear Pro', 'info@netgearpro.com', '+62-21-5550202', 'Surabaya, Indonesia'),
('DataStore Inc', 'orders@datastore.com', '+62-21-5550303', 'Bandung, Indonesia');

INSERT INTO products (name, sku, category_id, supplier_id, price, stock) VALUES
('Managed Switch 24-Port', 'SW-24P-001', 2, 2, 4500000.00, 25),
('SSD 1TB NVMe', 'SSD-1TB-001', 3, 3, 1200000.00, 100),
('Raspberry Pi 4 8GB', 'RPI4-8GB', 1, 1, 950000.00, 50),
('Cat6 Cable 305m', 'CAT6-305', 2, 2, 850000.00, 30),
('USB-C Hub 7-in-1', 'HUB-7IN1', 1, 1, 350000.00, 75);

INSERT INTO transactions (product_id, qty, type, notes) VALUES
(1, 10, 'IN', 'Initial stock'),
(2, 50, 'IN', 'Bulk purchase'),
(3, 20, 'IN', 'Restock'),
(4, 15, 'IN', 'Initial stock'),
(5, 30, 'IN', 'Initial stock'),
(1, 2, 'OUT', 'Customer order #1001'),
(3, 5, 'OUT', 'Lab deployment');
