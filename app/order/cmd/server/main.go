package main

import (
	"context"
	"flag"
	"os"

	"kratos-micro-starter/app/order/internal/conf"

	"github.com/go-kratos/kratos/contrib/registry/etcd/v2"
	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/config/file"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/go-kratos/kratos/v2/registry"
	"github.com/go-kratos/kratos/v2/transport/grpc"
	"github.com/go-kratos/kratos/v2/transport/http"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/resource"
	tracesdk "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.4.0"
	clientv3 "go.etcd.io/etcd/client/v3"
)

// go build -ldflags "-X main.Version=x.y.z"
var (
	Name    = "order.service"
	Version string
	id, _   = os.Hostname()

	flagconf string
)

func init() {
	flag.StringVar(&flagconf, "conf", "../../configs", "config path, eg: -conf config.yaml")
}

func newApp(logger log.Logger, gs *grpc.Server, hs *http.Server, r registry.Registrar) *kratos.App {
	opts := []kratos.Option{
		kratos.ID(id),
		kratos.Name(Name),
		kratos.Version(Version),
		kratos.Metadata(map[string]string{}),
		kratos.Logger(logger),
		kratos.Server(gs, hs),
	}
	if r != nil {
		opts = append(opts, kratos.Registrar(r))
	}
	return kratos.New(opts...)
}

func main() {
	flag.Parse()

	// 加载配置
	c := config.New(
		config.WithSource(file.NewSource(flagconf)),
	)
	defer c.Close()

	if err := c.Load(); err != nil {
		panic(err)
	}

	var bc conf.Bootstrap
	if err := c.Scan(&bc); err != nil {
		panic(err)
	}

	// 初始化日志
	logger := log.With(log.NewStdLogger(os.Stdout),
		"ts", log.DefaultTimestamp,
		"caller", log.DefaultCaller,
		"service.id", id,
		"service.name", Name,
		"service.version", Version,
		"trace.id", tracing.TraceID(),
		"span.id", tracing.SpanID(),
	)

	// 初始化 OpenTelemetry Tracer
	if bc.Trace != nil && bc.Trace.Endpoint != "" {
		if err := initTracer(bc.Trace.Endpoint); err != nil {
			log.NewHelper(logger).Warnf("init tracer error: %v", err)
		}
	}

	// 初始化 Etcd（同时用于注册和发现）
	var r registry.Registrar
	var d registry.Discovery
	if bc.Registry != nil && len(bc.Registry.Endpoints) > 0 {
		etcdClient, err := clientv3.New(clientv3.Config{
			Endpoints: bc.Registry.Endpoints,
		})
		if err != nil {
			log.NewHelper(logger).Warnf("connect etcd error: %v", err)
		} else {
			reg := etcd.New(etcdClient)
			r = reg
			d = reg
		}
	}

	// Wire 注入并启动
	app, cleanup, err := wireApp(bc.Server, bc.Data, bc.Auth, r, d, logger)
	if err != nil {
		panic(err)
	}
	defer cleanup()

	if err := app.Run(); err != nil {
		log.NewHelper(logger).Errorf("app run error: %v", err)
	}
}

// initTracer 初始化 OpenTelemetry Tracer（OTLP HTTP 导出到 Jaeger）
func initTracer(endpoint string) error {
	exp, err := otlptracehttp.New(context.Background(),
		otlptracehttp.WithEndpoint(endpoint),
		otlptracehttp.WithInsecure(),
	)
	if err != nil {
		return err
	}
	tp := tracesdk.NewTracerProvider(
		tracesdk.WithBatcher(exp),
		tracesdk.WithResource(resource.NewSchemaless(
			semconv.ServiceNameKey.String(Name),
			semconv.ServiceVersionKey.String(Version),
		)),
	)
	otel.SetTracerProvider(tp)
	return nil
}
