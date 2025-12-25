-- Migration: Create initial schema
-- Đây là file migration để tạo database schema
-- Trong production, nên dùng migration tool như golang-migrate

-- Tạo extension cho UUID
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Bảng users: Lưu thông tin người dùng
-- Sử dụng UUID làm primary key thay vì auto-increment integer
-- UUID giúp tránh expose thông tin về số lượng users
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    full_name VARCHAR(255) NOT NULL,
    role VARCHAR(50) NOT NULL DEFAULT 'user', -- 'user' hoặc 'admin'
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Index trên email để tối ưu query login (tìm user theo email)
-- Index giúp query nhanh hơn bằng cách sử dụng B-Tree structure
-- Thay vì scan toàn bộ table (Seq Scan), database sẽ dùng Index Scan
CREATE INDEX idx_users_email ON users(email);

-- Index trên role để tối ưu query tìm admin users
CREATE INDEX idx_users_role ON users(role);

-- Bảng products: Lưu thông tin sản phẩm
CREATE TABLE IF NOT EXISTS products (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL,
    description TEXT,
    price DECIMAL(10, 2) NOT NULL CHECK (price >= 0), -- CHECK constraint đảm bảo price >= 0
    stock INTEGER NOT NULL DEFAULT 0 CHECK (stock >= 0),
    category VARCHAR(100),
    image_url VARCHAR(500),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Composite index trên (category, price) để tối ưu query filter theo category và sort theo price
-- Composite index hữu ích khi query thường filter theo nhiều cột
CREATE INDEX idx_products_category_price ON products(category, price);

-- Index trên name để tối ưu search
CREATE INDEX idx_products_name ON products(name);

-- Bảng orders: Lưu thông tin đơn hàng
CREATE TABLE IF NOT EXISTS orders (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL,
    total_amount DECIMAL(10, 2) NOT NULL CHECK (total_amount >= 0),
    status VARCHAR(50) NOT NULL DEFAULT 'pending', -- 'pending', 'processing', 'completed', 'cancelled'
    shipping_address TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- Foreign key constraint đảm bảo referential integrity
    -- ON DELETE CASCADE: Khi user bị xóa, orders của user đó cũng bị xóa
    CONSTRAINT fk_orders_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- Index trên user_id để tối ưu query lấy orders của một user
CREATE INDEX idx_orders_user_id ON orders(user_id);

-- Composite index trên (user_id, created_at) để tối ưu query lấy orders của user và sort theo thời gian
CREATE INDEX idx_orders_user_created ON orders(user_id, created_at DESC);

-- Index trên status để tối ưu query filter theo status
CREATE INDEX idx_orders_status ON orders(status);

-- Bảng order_items: Lưu chi tiết items trong mỗi order
-- Đây là bảng junction table trong mối quan hệ many-to-many giữa orders và products
CREATE TABLE IF NOT EXISTS order_items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    order_id UUID NOT NULL,
    product_id UUID NOT NULL,
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    price DECIMAL(10, 2) NOT NULL CHECK (price >= 0), -- Lưu price tại thời điểm order (snapshot)
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- Foreign keys
    CONSTRAINT fk_order_items_order FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE CASCADE,
    CONSTRAINT fk_order_items_product FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE RESTRICT
    -- ON DELETE RESTRICT: Không cho phép xóa product nếu đã có order_items
);

-- Composite index trên order_id để tối ưu query lấy tất cả items của một order
CREATE INDEX idx_order_items_order_id ON order_items(order_id);

-- Index trên product_id để tối ưu query thống kê sản phẩm bán chạy
CREATE INDEX idx_order_items_product_id ON order_items(product_id);

-- Function để tự động update updated_at timestamp
-- Trigger function này sẽ được gọi mỗi khi row được update
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Triggers để tự động update updated_at
CREATE TRIGGER update_users_updated_at BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_products_updated_at BEFORE UPDATE ON products
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_orders_updated_at BEFORE UPDATE ON orders
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

