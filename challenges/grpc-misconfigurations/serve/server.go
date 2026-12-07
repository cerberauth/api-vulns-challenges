package serve

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"log"
	"math/big"
	"net"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

const (
	protoFile   = "challenge/v1/users.proto"
	serviceName = "challenge.v1.Users"
	authToken   = "challenge-grpc-token"
)

// usersServer is the application service: both methods take and return a
// google.protobuf.StringValue so the schema needs no code generation.
type usersServer interface {
	GetUser(context.Context, *wrapperspb.StringValue) (*wrapperspb.StringValue, error)
	ListSecrets(context.Context, *wrapperspb.StringValue) (*wrapperspb.StringValue, error)
}

type users struct{}

func (users) GetUser(_ context.Context, in *wrapperspb.StringValue) (*wrapperspb.StringValue, error) {
	return wrapperspb.String(`{"id":"` + in.Value + `","name":"John Doe","email":"john@example.com"}`), nil
}

func (users) ListSecrets(context.Context, *wrapperspb.StringValue) (*wrapperspb.StringValue, error) {
	return wrapperspb.String(`["challenge-fake-api-key","challenge-fake-signing-key"]`), nil
}

func handler(method string, call func(usersServer, context.Context, *wrapperspb.StringValue) (*wrapperspb.StringValue, error)) grpc.MethodDesc {
	return grpc.MethodDesc{
		MethodName: method,
		Handler: func(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
			in := new(wrapperspb.StringValue)
			if err := dec(in); err != nil {
				return nil, err
			}
			h := func(ctx context.Context, req any) (any, error) {
				return call(srv.(usersServer), ctx, req.(*wrapperspb.StringValue))
			}
			if interceptor == nil {
				return h(ctx, in)
			}
			return interceptor(ctx, in, &grpc.UnaryServerInfo{Server: srv, FullMethod: "/" + serviceName + "/" + method}, h)
		},
	}
}

var serviceDesc = grpc.ServiceDesc{
	ServiceName: serviceName,
	HandlerType: (*usersServer)(nil),
	Methods: []grpc.MethodDesc{
		handler("GetUser", func(s usersServer, ctx context.Context, in *wrapperspb.StringValue) (*wrapperspb.StringValue, error) {
			return s.GetUser(ctx, in)
		}),
		handler("ListSecrets", func(s usersServer, ctx context.Context, in *wrapperspb.StringValue) (*wrapperspb.StringValue, error) {
			return s.ListSecrets(ctx, in)
		}),
	},
	Metadata: protoFile,
}

// registerSchema builds the file descriptor of the service at startup and
// registers it so server reflection can describe it.
func registerSchema() {
	method := func(name string) *descriptorpb.MethodDescriptorProto {
		return &descriptorpb.MethodDescriptorProto{
			Name:       proto.String(name),
			InputType:  proto.String(".google.protobuf.StringValue"),
			OutputType: proto.String(".google.protobuf.StringValue"),
		}
	}
	fd, err := protodesc.NewFile(&descriptorpb.FileDescriptorProto{
		Name:       proto.String(protoFile),
		Package:    proto.String("challenge.v1"),
		Syntax:     proto.String("proto3"),
		Dependency: []string{"google/protobuf/wrappers.proto"},
		Service: []*descriptorpb.ServiceDescriptorProto{{
			Name:   proto.String("Users"),
			Method: []*descriptorpb.MethodDescriptorProto{method("GetUser"), method("ListSecrets")},
		}},
	}, protoregistry.GlobalFiles)
	if err != nil {
		log.Fatal(err)
	}
	if err := protoregistry.GlobalFiles.RegisterFile(fd); err != nil {
		log.Fatal(err)
	}
}

func selfSignedCert() tls.Certificate {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		log.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "localhost"},
		DNSNames:     []string{"localhost"},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(365 * 24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		log.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}

func authInterceptor(vulnerable bool) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
		// vulnerable: GetUser is the one unary method left without authentication
		if vulnerable && strings.HasSuffix(info.FullMethod, "/GetUser") {
			return next(ctx, req)
		}
		md, _ := metadata.FromIncomingContext(ctx)
		for _, v := range md.Get("authorization") {
			if v == "Bearer "+authToken {
				return next(ctx, req)
			}
		}
		return nil, status.Error(codes.Unauthenticated, "missing or invalid credentials")
	}
}

// RunServer serves the challenge.v1.Users gRPC service.
//
// vulnerable: server reflection is enabled, the transport is plaintext and
// GetUser answers without authentication.
//
// fixed: reflection is off, the transport is TLS (self-signed certificate)
// and an interceptor requires a bearer token on every method.
func RunServer(port string, vulnerable bool) {
	registerSchema()

	opts := []grpc.ServerOption{grpc.UnaryInterceptor(authInterceptor(vulnerable))}
	if !vulnerable {
		opts = append(opts, grpc.Creds(credentials.NewServerTLSFromCert(func() *tls.Certificate { c := selfSignedCert(); return &c }())))
	}
	s := grpc.NewServer(opts...)
	s.RegisterService(&serviceDesc, users{})
	if vulnerable {
		reflection.Register(s)
	}

	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Server started at port", port)
	log.Fatal(s.Serve(lis))
}
