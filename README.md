# Sách Việt - Nhà sách trực tuyến

Final Assignment môn **Build Backend with Golang**: ứng dụng web client-server bán sách trực tuyến. Backend viết bằng Go (Gin), dữ liệu lưu trên Neon Postgres (cloud), client viết bằng React.

Backend cung cấp đủ 4 kiểu giao tiếp:

| Kiểu | Địa chỉ | Dùng cho |
|---|---|---|
| RESTful API + Swagger | `http://localhost:8080/api`, tài liệu tại `/swagger` | Toàn bộ chức năng của web |
| GraphQL | `http://localhost:8080/graphql` (có GraphiQL) | Truy vấn sách, giỏ hàng, đơn hàng, thống kê |
| WebSocket | `ws://localhost:8080/ws?token=<JWT>` | Thông báo đơn hàng và tồn kho thời gian thực |
| gRPC | `localhost:9090` | Tra cứu sách, kiểm tra tồn kho, theo dõi đơn dạng stream |

Dữ liệu sách là dữ liệu thật lấy từ bộ goodbooks-10k: 10.000 đầu sách, 5.841 tác giả, ảnh bìa từ Goodreads và Open Library.

## Bản chạy online

| | Địa chỉ |
|---|---|
| Web | https://sach-viet.onrender.com |
| Swagger | https://sach-viet.onrender.com/swagger |
| GraphQL (GraphiQL) | https://sach-viet.onrender.com/graphql |
| API trực tiếp | https://sach-viet-api.onrender.com/api/health |

Đăng nhập bằng [tài khoản dùng thử](#tài-khoản-dùng-thử). Máy chủ dùng gói miễn phí của Render nên tự ngủ khi lâu không có ai truy cập: lần mở đầu tiên có thể mất 30–50 giây để dữ liệu hiện ra, các lần sau nhanh bình thường. Bản online chạy REST, Swagger, GraphQL và WebSocket; gRPC chỉ dùng được khi chạy trên máy (Render không mở cổng gRPC ra ngoài).

## Chức năng

**Khách vãng lai**
- Xem, tìm kiếm sách theo tên, tác giả, ISBN; lọc theo thể loại, khoảng giá, số sao, còn hàng; sắp xếp và phân trang.
- Xem chi tiết sách, tác giả, đánh giá, sách cùng thể loại.
- Đăng ký, đăng nhập (JWT).

**Khách hàng**
- Giỏ hàng lưu trên máy chủ: thêm, sửa số lượng, xóa.
- Đặt hàng: kiểm tra tồn kho, trừ kho và tính phí giao hàng trong cùng một giao dịch. Miễn phí giao hàng cho đơn từ 300.000đ.
- Theo dõi đơn hàng, trạng thái tự cập nhật qua WebSocket; hủy đơn khi còn chờ xác nhận.
- Đánh giá sách 1-5 sao kèm nhận xét, cập nhật hồ sơ cá nhân.

**Quản trị viên**
- Dashboard: doanh thu 12 tháng, số đơn, sách bán chạy.
- Quản lý đơn hàng: chuyển trạng thái `pending → confirmed → shipping → delivered` hoặc `cancelled`, đơn mới hiện ngay không cần tải lại trang.
- Quản lý sách, thể loại, người dùng.

## Công nghệ

- **Backend:** Go 1.26, Gin, pgx/v5, golang-jwt, bcrypt, OpenAPI 3 tự sinh từ khai báo route (Swagger UI), graph-gophers/graphql-go, gorilla/websocket, gRPC + Protocol Buffers.
- **Frontend:** React 19, Vite 8, TypeScript, React Router 6, Playwright cho kiểm thử E2E.
- **Cơ sở dữ liệu:** Neon Postgres (aws-ap-southeast-1), migration SQL nhúng trong file chạy, có `COMMENT ON` cho từng bảng và cột.

## Cơ sở dữ liệu

10 bảng, mỗi bảng có trên 50 bản ghi thật, các bảng chủ chốt trên 10.000 bản ghi:

| Bảng | Mô tả | Số bản ghi |
|---|---|---|
| `users` | Khách hàng và quản trị viên | 1.502 |
| `authors` | Tác giả, dịch giả, họa sĩ minh họa | 5.841 |
| `categories` | Thể loại sách | 22 |
| `books` | Đầu sách đang bán | 10.000 |
| `book_authors` | Nối nhiều-nhiều sách và tác giả | 13.209 |
| `book_categories` | Nối nhiều-nhiều sách và thể loại | 23.334 |
| `reviews` | Đánh giá, mỗi khách một đánh giá trên một sách | 30.000 |
| `cart_items` | Giỏ hàng của từng khách | 754 |
| `orders` | Đơn hàng | 12.000 |
| `order_items` | Từng dòng sách trong đơn | 21.125 |

Đặc tả từng trường dữ liệu nằm trong `docs/dac-ta-du-lieu.html`.

### Sơ đồ ERD

![Sơ đồ ERD](docs/diagrams/erd.png)

### Sơ đồ use case

![Sơ đồ use case](docs/diagrams/usecase.png)

File nguồn `.drawio` nằm cùng thư mục, mở bằng [diagrams.net](https://app.diagrams.net) để chỉnh sửa.

## Cấu trúc thư mục

```
backend/
  cmd/
    server/        máy chủ HTTP (REST, Swagger, GraphQL, WebSocket) + gRPC
    seed/          tạo bảng và nạp dữ liệu mẫu
    migrate/       chỉ chạy migration
    grpc-client/   client gRPC dòng lệnh để thử dịch vụ
  internal/
    httpapi/       route REST, sinh OpenAPI, Swagger UI
    gql/           schema và resolver GraphQL
    grpcapi/       dịch vụ gRPC và mã sinh từ proto
    realtime/      hub WebSocket, phát sự kiện đơn hàng
    service/       nghiệp vụ: xác thực, giỏ hàng, đặt hàng, thống kê
    repository/    truy vấn Postgres bằng pgx
    model/  config/  database/  seed/  memstore/  textutil/
  migrations/      001_init.sql
  proto/           bookstore/v1/bookstore.proto
  seed/data/       books.csv, categories.csv
frontend/
  src/             trang, component, store, gọi API
  e2e/             kịch bản Playwright
docs/              sơ đồ ERD, use case, đặc tả dữ liệu
Makefile           các lệnh chạy nhanh
render.yaml        cấu hình triển khai lên Render (Blueprint)
backend/Dockerfile đóng gói backend thành image Docker
```

## Cài đặt và chạy

### Yêu cầu

- Go 1.26 trở lên
- Node.js 20 trở lên
- Một cơ sở dữ liệu Neon Postgres (gói miễn phí là đủ), hoặc Postgres 15+ bất kỳ
- (Tùy chọn) `make`, `protoc` nếu muốn sinh lại mã gRPC

### 1. Lấy mã nguồn

```bash
git clone https://github.com/ShiroganeIXV/golang-final-assignment.git
cd golang-final-assignment
```

### 2. Cấu hình kết nối

```bash
cp backend/.env.example backend/.env
```

Mở `backend/.env` và điền:

| Biến | Ý nghĩa |
|---|---|
| `DATABASE_URL` | Chuỗi kết nối Neon, lấy ở mục **Connection string** trên trang Neon |
| `JWT_SECRET` | Chuỗi ngẫu nhiên dài ít nhất 32 ký tự |
| `HTTP_ADDR` | Cổng REST/GraphQL/WebSocket, mặc định `:8080` |
| `GRPC_ADDR` | Cổng gRPC, mặc định `:9090` |
| `CORS_ORIGINS` | Địa chỉ web được phép gọi API, ví dụ `http://localhost:5173,http://127.0.0.1:5173` |

### 3. Tạo bảng và nạp dữ liệu

```bash
cd backend
go run ./cmd/seed
```

Lệnh này xóa dữ liệu cũ, tạo lại 10 bảng và nạp toàn bộ dữ liệu, mất khoảng 10 giây. Có thể chạy lại bất cứ lúc nào để đưa dữ liệu về trạng thái ban đầu.

### 4. Chạy backend

```bash
go run ./cmd/server
```

Khi thấy log máy chủ lắng nghe ở `:8080` và `:9090` là đã sẵn sàng. Kiểm tra nhanh: `curl http://localhost:8080/api/health`.

### 5. Chạy frontend

Mở terminal khác:

```bash
cd frontend
npm install
npm run dev
```

Mở `http://localhost:5173`. Vite tự chuyển tiếp `/api`, `/graphql`, `/swagger`, `/ws` sang backend. Nếu backend chạy ở địa chỉ khác, đặt biến `BACKEND_URL` trước khi `npm run dev`.

Dùng `make` thì có thể gõ gọn: `make migrate-seed`, `make run`, `make frontend-dev`.

### Tài khoản dùng thử

| Vai trò | Email | Mật khẩu |
|---|---|---|
| Quản trị viên | `admin@sachviet.vn` | `Admin@123` |
| Khách hàng | `khachhang@sachviet.vn` | `Khach@123` |

1.500 khách hàng sinh tự động khác cũng dùng mật khẩu `Khach@123`.

## Dùng thử các API

### REST

Mở `http://localhost:8080/swagger` để xem và gọi thử 33 endpoint. Bấm **Authorize**, dán token nhận được từ `POST /api/auth/login` để gọi các endpoint cần đăng nhập.

```bash
curl "http://localhost:8080/api/books?q=tolkien&sort=rating&pageSize=3"
```

### GraphQL

Mở `http://localhost:8080/graphql` để dùng GraphiQL:

```graphql
query {
  books(query: "tolkien", pageSize: 3) {
    pageInfo { total }
    items { title price authors { name } categories { name } }
  }
}
```

Với các truy vấn cần đăng nhập (`me`, `cart`, `myOrders`, `placeOrder`...), lấy token từ mutation `login` rồi thêm header `Authorization: Bearer <token>`. Máy chủ giới hạn độ sâu truy vấn ở 15 cấp để chặn truy vấn lồng quá sâu.

### WebSocket

Kết nối `ws://localhost:8080/ws?token=<JWT>`. Không kèm token vẫn kết nối được nhưng chỉ nhận sự kiện tồn kho. Các sự kiện được phát:

| Sự kiện | Người nhận |
|---|---|
| `order.created` | Chủ đơn hàng và quản trị viên |
| `order.status_changed` | Chủ đơn hàng và quản trị viên |
| `book.stock_changed` | Mọi kết nối, kể cả khách chưa đăng nhập |

### gRPC

Dịch vụ khai báo trong `backend/proto/bookstore/v1/bookstore.proto`:

- `BookService`: `GetBook`, `SearchBooks`, `ListCategories`, `CheckStock`
- `OrderService`: `GetOrder`, `WatchOrders` (server streaming, cần JWT trong metadata `authorization`)

Chạy client có sẵn:

```bash
cd backend
go run ./cmd/grpc-client -q "harry potter"
go run ./cmd/grpc-client -email admin@sachviet.vn -password Admin@123 -watch 30s
```

Lệnh thứ hai vừa tra cứu sách vừa lắng nghe sự kiện đơn hàng trong 30 giây; đặt một đơn trên web để thấy sự kiện hiện ra.

## Triển khai lên Render

Repo có sẵn `render.yaml` khai báo 2 dịch vụ trên Render (vùng Singapore, gói miễn phí):

| Dịch vụ | Loại | Nội dung |
|---|---|---|
| `sach-viet-api` | Web service (Docker) | Build `backend/Dockerfile`, chạy cổng 10000, kiểm tra sống tại `/api/health` |
| `sach-viet` | Static site | Build `frontend` bằng `npm run build`, chuyển tiếp `/api`, `/graphql`, `/swagger` sang `sach-viet-api` |

Các bước:

1. Đưa code lên GitHub (repo public hoặc đã kết nối với Render).
2. Trên Render chọn **New → Blueprint**, dán địa chỉ repo, đặt tên rồi bấm tiếp.
3. Điền giá trị cho `DATABASE_URL` (chuỗi kết nối Neon) **trước khi** bấm **Deploy Blueprint**. Bỏ trống thì backend dừng ngay với lỗi `thiếu biến môi trường DATABASE_URL`; khi đó vào **Environment** của `sach-viet-api` thêm biến này rồi chọn **Save, rebuild, and deploy**.
4. `JWT_SECRET` được Render tự sinh ngẫu nhiên, `CORS_ORIGINS` và `HTTP_ADDR` đã khai báo sẵn.

Sau lần đầu, mỗi lần push lên nhánh `main` Render tự build và triển khai lại.

Nếu Render đặt tên miền khác (ví dụ thêm hậu tố vì trùng tên), sửa các địa chỉ `sach-viet-api.onrender.com` và `sach-viet.onrender.com` trong `render.yaml` cho khớp. Biến `VITE_WS_URL` của web tĩnh là địa chỉ WebSocket của backend (`wss://.../ws`) vì Render không chuyển tiếp WebSocket qua web tĩnh; khi chạy trên máy không cần đặt biến này.

## Kiểm thử

```bash
cd backend
go test ./...            # 44 unit test: service, REST, GraphQL, gRPC, WebSocket, repository
go test -cover ./...     # kèm độ phủ
go test -race ./...      # kiểm tra tranh chấp dữ liệu
```

Kiểm thử giao diện (cần backend và frontend đang chạy):

```bash
cd frontend
npx playwright install chromium
npx playwright test
```

## Xử lý sự cố

| Hiện tượng | Cách xử lý |
|---|---|
| `connect: connection refused` hoặc lỗi TLS khi seed | Kiểm tra `DATABASE_URL`, nhớ giữ `?sslmode=require` |
| Đăng nhập báo lỗi 403 | Thêm địa chỉ web đang mở vào `CORS_ORIGINS` rồi khởi động lại backend |
| Cổng 8080, 9090 hoặc 5173 đã bị dùng | Đổi `HTTP_ADDR`/`GRPC_ADDR` trong `.env`, hoặc chạy `npm run dev -- --port 5174` |
| Web online không có dữ liệu ở lần mở đầu | Backend trên Render đang thức dậy, chờ 30–50 giây rồi tải lại trang |
| Neon báo database đang ngủ | Gói miễn phí tự tạm dừng khi không dùng, lần gọi đầu chậm vài giây rồi chạy bình thường |
