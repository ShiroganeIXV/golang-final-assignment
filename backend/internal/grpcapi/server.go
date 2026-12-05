package grpcapi

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"

	pb "sachviet/internal/grpcapi/bookstorev1"
	"sachviet/internal/model"
	"sachviet/internal/realtime"
	"sachviet/internal/service"
)

type Subscriber interface {
	Subscribe(buffer int) (<-chan service.Event, func())
}

type identityKey struct{}

func NewServer(svc *service.Services, events Subscriber) *grpc.Server {
	auth := &authenticator{verify: svc.Auth.Verify}
	srv := grpc.NewServer(
		grpc.ChainUnaryInterceptor(auth.unary),
		grpc.ChainStreamInterceptor(auth.stream),
	)
	pb.RegisterBookServiceServer(srv, &BookServer{svc: svc})
	pb.RegisterOrderServiceServer(srv, &OrderServer{svc: svc, events: events})
	reflection.Register(srv)
	return srv
}

type authenticator struct {
	verify func(token string) (service.Identity, error)
}

func (a *authenticator) identify(ctx context.Context) (context.Context, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	values := md.Get("authorization")
	if len(values) == 0 {
		return ctx, nil
	}
	h := values[0]
	if len(h) <= 7 || !strings.EqualFold(h[:7], "bearer ") {
		return ctx, status.Error(codes.Unauthenticated, "header authorization phải có dạng Bearer <token>")
	}
	who, err := a.verify(strings.TrimSpace(h[7:]))
	if err != nil {
		return ctx, status.Error(codes.Unauthenticated, err.Error())
	}
	return context.WithValue(ctx, identityKey{}, who), nil
}

func (a *authenticator) unary(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	ctx, err := a.identify(ctx)
	if err != nil {
		return nil, err
	}
	return handler(ctx, req)
}

type wrappedStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (w *wrappedStream) Context() context.Context {
	return w.ctx
}

func (a *authenticator) stream(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	ctx, err := a.identify(ss.Context())
	if err != nil {
		return err
	}
	return handler(srv, &wrappedStream{ServerStream: ss, ctx: ctx})
}

func requireIdentity(ctx context.Context) (service.Identity, error) {
	who, ok := ctx.Value(identityKey{}).(service.Identity)
	if !ok || who.UserID == 0 {
		return who, status.Error(codes.Unauthenticated, model.ErrUnauthorized.Error())
	}
	return who, nil
}

func toStatus(err error) error {
	var verr *model.ValidationError
	switch {
	case err == nil:
		return nil
	case errors.As(err, &verr):
		parts := make([]string, 0, len(verr.Fields))
		for k, v := range verr.Fields {
			parts = append(parts, k+": "+v)
		}
		return status.Error(codes.InvalidArgument, verr.Error()+" ("+strings.Join(parts, "; ")+")")
	case errors.Is(err, model.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, model.ErrUnauthorized):
		return status.Error(codes.Unauthenticated, err.Error())
	case errors.Is(err, model.ErrForbidden):
		return status.Error(codes.PermissionDenied, err.Error())
	case errors.Is(err, model.ErrInvalidStatus), errors.Is(err, model.ErrConflict):
		return status.Error(codes.FailedPrecondition, err.Error())
	}
	return status.Error(codes.Internal, "lỗi máy chủ")
}

type BookServer struct {
	pb.UnimplementedBookServiceServer
	svc *service.Services
}

func toPBBook(b model.Book) *pb.Book {
	out := &pb.Book{
		Id: b.ID, Title: b.Title, OriginalTitle: b.OriginalTitle, Isbn13: b.ISBN13, CoverUrl: b.CoverURL,
		Price: int64(b.Price), Stock: int32(b.Stock), AverageRating: b.AverageRating,
		RatingsCount: int32(b.RatingsCount), SoldCount: int32(b.SoldCount),
	}
	if b.PublicationYear != nil {
		out.PublicationYear = int32(*b.PublicationYear)
	}
	for _, a := range b.Authors {
		out.Authors = append(out.Authors, &pb.Author{Id: a.ID, Name: a.Name})
	}
	for _, c := range b.Categories {
		out.Categories = append(out.Categories, &pb.Category{Id: c.ID, Name: c.Name, Slug: c.Slug})
	}
	return out
}

func (s *BookServer) GetBook(ctx context.Context, req *pb.GetBookRequest) (*pb.Book, error) {
	b, err := s.svc.Catalog.GetBook(ctx, req.GetId())
	if err != nil {
		return nil, toStatus(err)
	}
	return toPBBook(b), nil
}

func (s *BookServer) SearchBooks(ctx context.Context, req *pb.SearchBooksRequest) (*pb.SearchBooksResponse, error) {
	page, err := s.svc.Catalog.ListBooks(ctx, model.BookFilter{
		Query: req.GetQuery(), CategoryID: req.GetCategoryId(), MinPrice: int(req.GetMinPrice()), MaxPrice: int(req.GetMaxPrice()),
		Sort: req.GetSort(), Page: int(req.GetPage()), PageSize: int(req.GetPageSize()),
	})
	if err != nil {
		return nil, toStatus(err)
	}
	out := &pb.SearchBooksResponse{Total: int32(page.Total), Page: int32(page.Page), TotalPages: int32(page.TotalPages)}
	for _, b := range page.Items {
		out.Books = append(out.Books, toPBBook(b))
	}
	return out, nil
}

func (s *BookServer) ListCategories(ctx context.Context, _ *pb.ListCategoriesRequest) (*pb.ListCategoriesResponse, error) {
	cats, err := s.svc.Catalog.Categories(ctx)
	if err != nil {
		return nil, toStatus(err)
	}
	out := &pb.ListCategoriesResponse{}
	for _, c := range cats {
		out.Categories = append(out.Categories, &pb.Category{Id: c.ID, Name: c.Name, Slug: c.Slug, BookCount: int32(c.BookCount)})
	}
	return out, nil
}

func (s *BookServer) CheckStock(ctx context.Context, req *pb.CheckStockRequest) (*pb.CheckStockResponse, error) {
	if len(req.GetBookIds()) == 0 || len(req.GetBookIds()) > 100 {
		return nil, status.Error(codes.InvalidArgument, "book_ids phải có từ 1 đến 100 phần tử")
	}
	out := &pb.CheckStockResponse{}
	for _, id := range req.GetBookIds() {
		b, err := s.svc.Catalog.GetBook(ctx, id)
		if errors.Is(err, model.ErrNotFound) {
			out.Items = append(out.Items, &pb.StockLevel{BookId: id, Title: "", Stock: 0, Available: false})
			continue
		}
		if err != nil {
			return nil, toStatus(err)
		}
		out.Items = append(out.Items, &pb.StockLevel{BookId: b.ID, Title: b.Title, Stock: int32(b.Stock), Available: b.Stock > 0})
	}
	return out, nil
}

type OrderServer struct {
	pb.UnimplementedOrderServiceServer
	svc    *service.Services
	events Subscriber
}

func toPBOrder(o model.Order) *pb.Order {
	out := &pb.Order{
		Id: o.ID, Code: o.Code, Status: o.Status, PaymentMethod: o.PaymentMethod, PaymentStatus: o.PaymentStatus,
		ShippingName: o.ShippingName, ShippingAddress: o.ShippingAddress, Subtotal: int64(o.Subtotal),
		ShippingFee: int64(o.ShippingFee), Total: int64(o.Total), CreatedAt: o.CreatedAt.Format(time.RFC3339),
	}
	for _, it := range o.Items {
		out.Items = append(out.Items, &pb.OrderItem{BookId: it.BookID, Title: it.Title, UnitPrice: int64(it.UnitPrice), Quantity: int32(it.Quantity), LineTotal: int64(it.LineTotal)})
	}
	return out
}

func (s *OrderServer) GetOrder(ctx context.Context, req *pb.GetOrderRequest) (*pb.Order, error) {
	who, err := requireIdentity(ctx)
	if err != nil {
		return nil, err
	}
	o, err := s.svc.Orders.Get(ctx, who, req.GetId())
	if err != nil {
		return nil, toStatus(err)
	}
	return toPBOrder(o), nil
}

func (s *OrderServer) WatchOrders(_ *pb.WatchOrdersRequest, stream pb.OrderService_WatchOrdersServer) error {
	who, err := requireIdentity(stream.Context())
	if err != nil {
		return err
	}
	if s.events == nil {
		return status.Error(codes.Unavailable, "máy chủ chưa bật luồng sự kiện")
	}
	events, cancel := s.events.Subscribe(64)
	defer cancel()
	for {
		select {
		case <-stream.Context().Done():
			return nil
		case e, ok := <-events:
			if !ok {
				return nil
			}
			if e.Type == service.EventStockChanged || !realtime.ShouldDeliver(e, who.UserID, who.IsAdmin()) {
				continue
			}
			payload, _ := json.Marshal(e.Data)
			if err := stream.Send(&pb.OrderEvent{Type: e.Type, UserId: e.UserID, PayloadJson: string(payload), CreatedAt: e.CreatedAt.Format(time.RFC3339)}); err != nil {
				return err
			}
		}
	}
}
