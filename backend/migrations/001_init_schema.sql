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
('Storage', 'Storage devices and media'),
('Server Hardware', 'Rack servers, blades, and datacenter components'),
('Peripherals', 'Keyboards, mice, monitors, and accessories'),
('Power & UPS', 'Power supplies, UPS units, and PDUs'),
('Security', 'Firewalls, cameras, and access control'),
('Software License', 'Operating systems and enterprise software licenses'),
('Cables & Connectors', 'Patch cables, fiber, and connector kits'),
('Cooling', 'Fans, heatsinks, and rack cooling units');

INSERT INTO suppliers (name, contact_email, phone, address) VALUES
('TechSupply Co', 'sales@techsupply.com', '+62-21-5550101', 'Jl. Sudirman No. 45, Jakarta Pusat'),
('NetGear Pro', 'info@netgearpro.com', '+62-21-5550202', 'Jl. Pemuda No. 88, Surabaya'),
('DataStore Inc', 'orders@datastore.com', '+62-21-5550303', 'Jl. Asia Afrika No. 12, Bandung'),
('ServerWorld ID', 'contact@serverworld.id', '+62-21-5550404', 'BSD City, Tangerang Selatan'),
('PowerGuard Systems', 'sales@powerguard.id', '+62-21-5550505', 'Jl. Gatot Subroto, Jakarta Selatan'),
('SecureNet Solutions', 'hello@securenet.id', '+62-21-5550606', 'Jl. HR Rasuna Said, Jakarta'),
('CableMart Indonesia', 'order@cablemart.id', '+62-21-5550707', 'Jl. Gajah Mada, Semarang'),
('CloudParts Asia', 'support@cloudparts.asia', '+62-21-5550808', 'Cyber Park, Bekasi'),
('InfraHub Distribution', 'bd@infrahub.id', '+62-21-5550909', 'Jl. Ahmad Yani, Makassar'),
('DigitalEdge Corp', 'procurement@digitaledge.id', '+62-21-5551010', 'Jl. Diponegoro, Denpasar');

INSERT INTO products (name, sku, category_id, supplier_id, price, stock) VALUES
('Managed Switch 24-Port', 'SW-24P-001', 2, 2, 4500000.00, 25),
('Managed Switch 48-Port PoE', 'SW-48P-POE', 2, 2, 8900000.00, 12),
('Core Router Enterprise', 'RT-CORE-001', 2, 8, 18500000.00, 6),
('Wireless Access Point WiFi 6', 'AP-W6-001', 2, 2, 2100000.00, 40),
('Firewall Appliance Gen3', 'FW-G3-001', 7, 6, 12500000.00, 8),
('SSD 1TB NVMe Enterprise', 'SSD-1TB-001', 3, 3, 1200000.00, 100),
('SSD 2TB NVMe Enterprise', 'SSD-2TB-001', 3, 3, 2200000.00, 65),
('HDD 4TB NAS', 'HDD-4TB-NAS', 3, 3, 950000.00, 80),
('RAID Controller 8-Port', 'RAID-8P-001', 3, 3, 3200000.00, 15),
('Raspberry Pi 4 8GB', 'RPI4-8GB', 1, 1, 950000.00, 50),
('USB-C Hub 7-in-1', 'HUB-7IN1', 5, 1, 350000.00, 75),
('Mechanical Keyboard RGB', 'KB-MEC-RGB', 5, 1, 890000.00, 45),
('27inch 4K Monitor', 'MON-27-4K', 5, 1, 4200000.00, 20),
('Cat6 Cable 305m Box', 'CAT6-305', 9, 7, 850000.00, 30),
('Fiber Patch Cord LC-LC 3m', 'FIB-LC-3M', 9, 7, 125000.00, 200),
('Rack Server 1U Xeon', 'SRV-1U-XEON', 4, 4, 28000000.00, 5),
('Rack Server 2U Dual CPU', 'SRV-2U-DUAL', 4, 4, 45000000.00, 3),
('ECC RAM 32GB DDR4', 'RAM-32-ECC', 4, 4, 1800000.00, 55),
('UPS 3000VA Online', 'UPS-3K-ON', 6, 5, 6500000.00, 18),
('PDU 16A Rack Mount', 'PDU-16A-RM', 6, 5, 1100000.00, 35),
('IP Camera 4MP PoE', 'CAM-4MP-POE', 7, 6, 780000.00, 60),
('NVR 16 Channel', 'NVR-16CH', 7, 6, 3400000.00, 14),
('Windows Server 2022 License', 'LIC-WS2022', 8, 9, 5200000.00, 25),
('VMware vSphere License', 'LIC-VSPHERE', 8, 9, 8900000.00, 10),
('Rack Fan Tray 2U', 'FAN-2U-001', 10, 8, 650000.00, 22);

INSERT INTO transactions (product_id, qty, type, notes) VALUES
(1, 10, 'IN', 'Initial stock'),
(2, 8, 'IN', 'Initial stock'),
(3, 4, 'IN', 'Initial stock'),
(4, 20, 'IN', 'Initial stock'),
(5, 5, 'IN', 'Initial stock'),
(6, 50, 'IN', 'Bulk purchase'),
(7, 30, 'IN', 'Bulk purchase'),
(8, 40, 'IN', 'Initial stock'),
(9, 10, 'IN', 'Initial stock'),
(10, 20, 'IN', 'Restock'),
(11, 30, 'IN', 'Initial stock'),
(12, 25, 'IN', 'Initial stock'),
(13, 10, 'IN', 'Initial stock'),
(14, 15, 'IN', 'Initial stock'),
(15, 100, 'IN', 'Bulk fiber order'),
(16, 3, 'IN', 'Datacenter procurement'),
(17, 2, 'IN', 'Datacenter procurement'),
(18, 20, 'IN', 'RAM bulk order'),
(19, 8, 'IN', 'Initial stock'),
(20, 12, 'IN', 'Initial stock'),
(21, 25, 'IN', 'CCTV project stock'),
(22, 6, 'IN', 'CCTV project stock'),
(23, 10, 'IN', 'License pool'),
(24, 5, 'IN', 'License pool'),
(25, 10, 'IN', 'Cooling stock'),
(1, 2, 'OUT', 'Customer order #1001'),
(3, 1, 'OUT', 'Branch office deployment'),
(4, 5, 'OUT', 'Office WiFi upgrade'),
(6, 8, 'OUT', 'Storage expansion project'),
(10, 5, 'OUT', 'Lab deployment'),
(11, 10, 'OUT', 'Workstation rollout'),
(13, 2, 'OUT', 'Design team monitors'),
(16, 1, 'OUT', 'Production server deploy'),
(18, 4, 'OUT', 'Memory upgrade ticket #442'),
(19, 2, 'OUT', 'Server room UPS install'),
(21, 8, 'OUT', 'Warehouse CCTV phase 1'),
(23, 2, 'OUT', 'New VM host licensing'),
(7, 3, 'OUT', 'Database server SSD upgrade'),
(14, 5, 'OUT', 'Network cabling job #88'),
(2, 1, 'OUT', 'Core switch replacement'),
(5, 1, 'OUT', 'Perimeter firewall refresh'),
(8, 6, 'OUT', 'NAS storage expansion'),
(12, 3, 'OUT', 'Developer keyboard request'),
(20, 2, 'OUT', 'Rack PDU addition'),
(22, 1, 'OUT', 'NVR for parking lot'),
(15, 20, 'OUT', 'Fiber backbone install'),
(9, 2, 'OUT', 'RAID rebuild spare'),
(24, 1, 'OUT', 'Virtualization cluster license');
