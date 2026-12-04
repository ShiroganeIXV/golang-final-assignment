CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE TABLE users (
    id            BIGSERIAL PRIMARY KEY,
    full_name     VARCHAR(120) NOT NULL,
    email         VARCHAR(160) NOT NULL UNIQUE,
    password_hash VARCHAR(100) NOT NULL,
    phone         VARCHAR(20),
    address       VARCHAR(255),
    role          VARCHAR(20)  NOT NULL DEFAULT 'customer' CHECK (role IN ('customer', 'admin')),
    avatar_url    VARCHAR(500),
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT now()
);
COMMENT ON TABLE users IS 'Tài khoản người dùng: khách hàng và quản trị viên';
COMMENT ON COLUMN users.id IS 'Khóa chính, tự tăng';
COMMENT ON COLUMN users.full_name IS 'Họ và tên đầy đủ, tối đa 120 ký tự';
COMMENT ON COLUMN users.email IS 'Email đăng nhập, duy nhất, lưu chữ thường';
COMMENT ON COLUMN users.password_hash IS 'Mật khẩu đã băm bằng bcrypt (cost 10), không lưu mật khẩu gốc';
COMMENT ON COLUMN users.phone IS 'Số điện thoại liên hệ, định dạng Việt Nam 10 số';
COMMENT ON COLUMN users.address IS 'Địa chỉ giao hàng mặc định';
COMMENT ON COLUMN users.role IS 'Vai trò: customer (khách hàng) hoặc admin (quản trị viên)';
COMMENT ON COLUMN users.avatar_url IS 'Đường dẫn ảnh đại diện';
COMMENT ON COLUMN users.created_at IS 'Thời điểm tạo tài khoản';
COMMENT ON COLUMN users.updated_at IS 'Thời điểm cập nhật gần nhất';

CREATE TABLE authors (
    id         BIGSERIAL PRIMARY KEY,
    name       VARCHAR(200) NOT NULL UNIQUE,
    slug       VARCHAR(220) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT now()
);
COMMENT ON TABLE authors IS 'Tác giả, dịch giả, họa sĩ minh họa';
COMMENT ON COLUMN authors.id IS 'Khóa chính, tự tăng';
COMMENT ON COLUMN authors.name IS 'Tên tác giả theo bản gốc, duy nhất';
COMMENT ON COLUMN authors.slug IS 'Chuỗi không dấu dùng trong URL, duy nhất';
COMMENT ON COLUMN authors.created_at IS 'Thời điểm thêm tác giả';

CREATE TABLE categories (
    id          BIGSERIAL PRIMARY KEY,
    name        VARCHAR(100) NOT NULL UNIQUE,
    slug        VARCHAR(120) NOT NULL UNIQUE,
    description VARCHAR(500) NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT now()
);
COMMENT ON TABLE categories IS 'Thể loại sách';
COMMENT ON COLUMN categories.id IS 'Khóa chính, tự tăng';
COMMENT ON COLUMN categories.name IS 'Tên thể loại tiếng Việt, duy nhất';
COMMENT ON COLUMN categories.slug IS 'Chuỗi không dấu dùng trong URL, duy nhất';
COMMENT ON COLUMN categories.description IS 'Mô tả ngắn về thể loại';
COMMENT ON COLUMN categories.created_at IS 'Thời điểm tạo thể loại';

CREATE TABLE books (
    id               BIGSERIAL PRIMARY KEY,
    title            VARCHAR(300)  NOT NULL,
    original_title   VARCHAR(300)  NOT NULL DEFAULT '',
    slug             VARCHAR(340)  NOT NULL UNIQUE,
    isbn13           VARCHAR(13),
    description      TEXT          NOT NULL DEFAULT '',
    cover_url        VARCHAR(500)  NOT NULL,
    price            INTEGER       NOT NULL CHECK (price >= 0),
    stock            INTEGER       NOT NULL DEFAULT 0 CHECK (stock >= 0),
    publication_year SMALLINT,
    language         VARCHAR(10)   NOT NULL DEFAULT 'en',
    average_rating   NUMERIC(3, 2) NOT NULL DEFAULT 0 CHECK (average_rating BETWEEN 0 AND 5),
    ratings_count    INTEGER       NOT NULL DEFAULT 0,
    sold_count       INTEGER       NOT NULL DEFAULT 0,
    created_at       TIMESTAMPTZ   NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ   NOT NULL DEFAULT now()
);
COMMENT ON TABLE books IS 'Đầu sách đang bán';
COMMENT ON COLUMN books.id IS 'Khóa chính, tự tăng';
COMMENT ON COLUMN books.title IS 'Tên sách hiển thị (có thể kèm tên bộ sách)';
COMMENT ON COLUMN books.original_title IS 'Tên gốc của tác phẩm';
COMMENT ON COLUMN books.slug IS 'Chuỗi không dấu dùng trong URL, duy nhất';
COMMENT ON COLUMN books.isbn13 IS 'Mã ISBN-13 của ấn bản';
COMMENT ON COLUMN books.description IS 'Giới thiệu nội dung sách';
COMMENT ON COLUMN books.cover_url IS 'Đường dẫn ảnh bìa (Goodreads hoặc Open Library)';
COMMENT ON COLUMN books.price IS 'Giá bán, đơn vị đồng (VND)';
COMMENT ON COLUMN books.stock IS 'Số lượng tồn kho, không âm';
COMMENT ON COLUMN books.publication_year IS 'Năm xuất bản lần đầu, âm với tác phẩm trước Công nguyên';
COMMENT ON COLUMN books.language IS 'Mã ngôn ngữ ấn bản (ISO 639)';
COMMENT ON COLUMN books.average_rating IS 'Điểm đánh giá trung bình từ 0 đến 5';
COMMENT ON COLUMN books.ratings_count IS 'Tổng số lượt đánh giá';
COMMENT ON COLUMN books.sold_count IS 'Tổng số bản đã bán qua các đơn không bị hủy';
COMMENT ON COLUMN books.created_at IS 'Thời điểm thêm sách';
COMMENT ON COLUMN books.updated_at IS 'Thời điểm cập nhật gần nhất';
CREATE INDEX idx_books_title_trgm ON books USING gin (title gin_trgm_ops);
CREATE INDEX idx_books_price ON books (price);
CREATE INDEX idx_books_rating ON books (average_rating DESC);
CREATE INDEX idx_books_sold ON books (sold_count DESC);

CREATE TABLE book_authors (
    book_id   BIGINT   NOT NULL REFERENCES books (id) ON DELETE CASCADE,
    author_id BIGINT   NOT NULL REFERENCES authors (id) ON DELETE CASCADE,
    position  SMALLINT NOT NULL DEFAULT 1,
    PRIMARY KEY (book_id, author_id)
);
COMMENT ON TABLE book_authors IS 'Bảng nối nhiều-nhiều giữa sách và tác giả';
COMMENT ON COLUMN book_authors.book_id IS 'Khóa ngoại tới books.id';
COMMENT ON COLUMN book_authors.author_id IS 'Khóa ngoại tới authors.id';
COMMENT ON COLUMN book_authors.position IS 'Thứ tự tác giả trên bìa sách, bắt đầu từ 1';
CREATE INDEX idx_book_authors_author ON book_authors (author_id);

CREATE TABLE book_categories (
    book_id     BIGINT NOT NULL REFERENCES books (id) ON DELETE CASCADE,
    category_id BIGINT NOT NULL REFERENCES categories (id) ON DELETE CASCADE,
    PRIMARY KEY (book_id, category_id)
);
COMMENT ON TABLE book_categories IS 'Bảng nối nhiều-nhiều giữa sách và thể loại';
COMMENT ON COLUMN book_categories.book_id IS 'Khóa ngoại tới books.id';
COMMENT ON COLUMN book_categories.category_id IS 'Khóa ngoại tới categories.id';
CREATE INDEX idx_book_categories_category ON book_categories (category_id);

CREATE TABLE reviews (
    id         BIGSERIAL PRIMARY KEY,
    book_id    BIGINT      NOT NULL REFERENCES books (id) ON DELETE CASCADE,
    user_id    BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    rating     SMALLINT    NOT NULL CHECK (rating BETWEEN 1 AND 5),
    comment    TEXT        NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (book_id, user_id)
);
COMMENT ON TABLE reviews IS 'Đánh giá của khách hàng cho sách, mỗi khách một đánh giá trên một sách';
COMMENT ON COLUMN reviews.id IS 'Khóa chính, tự tăng';
COMMENT ON COLUMN reviews.book_id IS 'Khóa ngoại tới books.id';
COMMENT ON COLUMN reviews.user_id IS 'Khóa ngoại tới users.id';
COMMENT ON COLUMN reviews.rating IS 'Số sao từ 1 đến 5';
COMMENT ON COLUMN reviews.comment IS 'Nội dung nhận xét';
COMMENT ON COLUMN reviews.created_at IS 'Thời điểm đánh giá';
CREATE INDEX idx_reviews_book ON reviews (book_id, created_at DESC);

CREATE TABLE cart_items (
    user_id  BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    book_id  BIGINT      NOT NULL REFERENCES books (id) ON DELETE CASCADE,
    quantity INTEGER     NOT NULL CHECK (quantity BETWEEN 1 AND 99),
    added_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, book_id)
);
COMMENT ON TABLE cart_items IS 'Giỏ hàng lưu trên máy chủ của từng khách hàng';
COMMENT ON COLUMN cart_items.user_id IS 'Khóa ngoại tới users.id';
COMMENT ON COLUMN cart_items.book_id IS 'Khóa ngoại tới books.id';
COMMENT ON COLUMN cart_items.quantity IS 'Số lượng từ 1 đến 99';
COMMENT ON COLUMN cart_items.added_at IS 'Thời điểm thêm vào giỏ';

CREATE TABLE orders (
    id               BIGSERIAL PRIMARY KEY,
    code             VARCHAR(20)  NOT NULL UNIQUE,
    user_id          BIGINT       NOT NULL REFERENCES users (id),
    status           VARCHAR(20)  NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'confirmed', 'shipping', 'delivered', 'cancelled')),
    payment_method   VARCHAR(20)  NOT NULL CHECK (payment_method IN ('cod', 'bank_transfer', 'vnpay')),
    payment_status   VARCHAR(20)  NOT NULL DEFAULT 'unpaid' CHECK (payment_status IN ('unpaid', 'paid', 'refunded')),
    shipping_name    VARCHAR(120) NOT NULL,
    shipping_phone   VARCHAR(20)  NOT NULL,
    shipping_address VARCHAR(255) NOT NULL,
    subtotal         INTEGER      NOT NULL CHECK (subtotal >= 0),
    shipping_fee     INTEGER      NOT NULL DEFAULT 0 CHECK (shipping_fee >= 0),
    total            INTEGER      NOT NULL CHECK (total >= 0),
    note             VARCHAR(500) NOT NULL DEFAULT '',
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT now()
);
COMMENT ON TABLE orders IS 'Đơn hàng';
COMMENT ON COLUMN orders.id IS 'Khóa chính, tự tăng';
COMMENT ON COLUMN orders.code IS 'Mã đơn hiển thị cho khách, dạng SV + ngày + số thứ tự, duy nhất';
COMMENT ON COLUMN orders.user_id IS 'Khóa ngoại tới users.id, khách đặt hàng';
COMMENT ON COLUMN orders.status IS 'Trạng thái: pending, confirmed, shipping, delivered, cancelled';
COMMENT ON COLUMN orders.payment_method IS 'Hình thức thanh toán: cod, bank_transfer, vnpay';
COMMENT ON COLUMN orders.payment_status IS 'Trạng thái thanh toán: unpaid, paid, refunded';
COMMENT ON COLUMN orders.shipping_name IS 'Tên người nhận';
COMMENT ON COLUMN orders.shipping_phone IS 'Số điện thoại người nhận';
COMMENT ON COLUMN orders.shipping_address IS 'Địa chỉ giao hàng';
COMMENT ON COLUMN orders.subtotal IS 'Tổng tiền hàng (VND)';
COMMENT ON COLUMN orders.shipping_fee IS 'Phí giao hàng (VND), miễn phí khi tiền hàng từ 300.000đ';
COMMENT ON COLUMN orders.total IS 'Tổng thanh toán = subtotal + shipping_fee';
COMMENT ON COLUMN orders.note IS 'Ghi chú của khách';
COMMENT ON COLUMN orders.created_at IS 'Thời điểm đặt hàng';
COMMENT ON COLUMN orders.updated_at IS 'Thời điểm cập nhật trạng thái gần nhất';
CREATE INDEX idx_orders_user ON orders (user_id, created_at DESC);
CREATE INDEX idx_orders_status ON orders (status);
CREATE INDEX idx_orders_created ON orders (created_at);

CREATE TABLE order_items (
    id         BIGSERIAL PRIMARY KEY,
    order_id   BIGINT       NOT NULL REFERENCES orders (id) ON DELETE CASCADE,
    book_id    BIGINT       NOT NULL REFERENCES books (id),
    title      VARCHAR(300) NOT NULL,
    unit_price INTEGER      NOT NULL CHECK (unit_price >= 0),
    quantity   INTEGER      NOT NULL CHECK (quantity > 0),
    line_total INTEGER      NOT NULL CHECK (line_total >= 0)
);
COMMENT ON TABLE order_items IS 'Chi tiết từng dòng sách trong đơn hàng';
COMMENT ON COLUMN order_items.id IS 'Khóa chính, tự tăng';
COMMENT ON COLUMN order_items.order_id IS 'Khóa ngoại tới orders.id';
COMMENT ON COLUMN order_items.book_id IS 'Khóa ngoại tới books.id';
COMMENT ON COLUMN order_items.title IS 'Tên sách tại thời điểm đặt (lưu lại để không đổi theo sách)';
COMMENT ON COLUMN order_items.unit_price IS 'Đơn giá tại thời điểm đặt (VND)';
COMMENT ON COLUMN order_items.quantity IS 'Số lượng đặt, lớn hơn 0';
COMMENT ON COLUMN order_items.line_total IS 'Thành tiền = unit_price x quantity';
CREATE INDEX idx_order_items_order ON order_items (order_id);
CREATE INDEX idx_order_items_book ON order_items (book_id);
