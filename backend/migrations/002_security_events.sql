-- Security events for Server 1 monitoring (WAF, Fail2ban, Suricata)
USE uas_arkam;

CREATE TABLE IF NOT EXISTS security_events (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    source ENUM('WAF', 'FAIL2BAN', 'IDS', 'IPS') NOT NULL,
    event_type VARCHAR(80) NOT NULL,
    severity ENUM('LOW', 'MEDIUM', 'HIGH', 'CRITICAL') NOT NULL DEFAULT 'MEDIUM',
    source_ip VARCHAR(45),
    target VARCHAR(255),
    message TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_security_source (source),
    INDEX idx_security_created_at (created_at),
    INDEX idx_security_source_ip (source_ip)
);

-- Sample events for local dev / demo
INSERT INTO security_events (source, event_type, severity, source_ip, target, message) VALUES
('WAF', 'SQL_INJECTION', 'HIGH', '192.168.1.100', '/api/products?id=1', 'ModSecurity blocked SQL injection attempt'),
('WAF', 'XSS', 'HIGH', '192.168.1.101', '/api/categories', 'ModSecurity blocked XSS payload in request body'),
('FAIL2BAN', 'SSH_BAN', 'CRITICAL', '10.0.0.50', 'sshd', 'IP banned after 3 failed SSH login attempts'),
('IDS', 'PORT_SCAN', 'MEDIUM', '10.0.0.55', '203.0.113.10', 'Suricata detected TCP port scan'),
('IPS', 'HTTP_SCANNER', 'HIGH', '10.0.0.60', '203.0.113.10', 'Suricata rejected directory brute-force pattern'),
('WAF', 'PATH_TRAVERSAL', 'HIGH', '192.168.1.102', '/api/../../../etc/passwd', 'ModSecurity blocked path traversal'),
('FAIL2BAN', 'WAF_BAN', 'HIGH', '192.168.1.100', 'nginx-modsecurity', 'IP banned after repeated WAF violations'),
('IDS', 'WEB_ATTACK', 'MEDIUM', '10.0.0.61', '203.0.113.10', 'Suricata ET WEB_SERVER SQL injection attempt');
