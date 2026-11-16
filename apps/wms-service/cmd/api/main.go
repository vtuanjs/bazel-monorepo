package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	adjustrequestdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/adjust_request/repository/db"
	checkingdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/checking/repository/db"
	customfielddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/repository/db"
	driverdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/driver/repository/db"
	inboundorderdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/repository/db"
	labeldb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/label/repository/db"
	locationdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/location/repository/db"
	metadatadb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/repository/db"
	outboundorderdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/repository/db"
	partnerdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/partner/repository/db"
	pointdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/point/repository/db"
	productdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/product/repository/db"
	reportdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/report/repository/db"
	systemsettingdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/system_setting/repository/db"
	transferrequestdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/transfer_request/repository/db"
	truckdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/truck/repository/db"
	usersettingdb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/user_setting/repository/db"
	warehousedb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/repository/db"

	"connectrpc.com/connect"
	"connectrpc.com/otelconnect"
	"go.opentelemetry.io/contrib/instrumentation/runtime"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/config"
	middleware "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/middlewares"
	adjustrequestrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/adjust_request/repository"
	adjustrequesttransport "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/adjust_request/transport"
	adjustrequestusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/adjust_request/usecase"
	attachmentsrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/attachments/repository"
	attachmentsusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/attachments/usecase"
	checkingrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/checking/repository"
	checkingtransport "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/checking/transport"
	checkingusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/checking/usecase"
	counterrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/repository"
	counterusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/counter/usecase"
	customfieldrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/repository"
	customfieldtransport "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/transport"
	customfieldusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/usecase"
	driverrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/driver/repository"
	drivertransport "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/driver/transport"
	driverusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/driver/usecase"
	iamprojectiontransport "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/iam_projection/transport"
	inboundorderrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/repository"
	inboundordertransport "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/transport"
	inboundorderusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inbound_order/usecase"
	inventoryrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/repository"
	inventorytransport "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/transport"
	inventoryusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/inventory/usecase"
	labelrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/label/repository"
	labeltransport "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/label/transport"
	labelusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/label/usecase"
	locationtransport "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/location/transport"
	locationusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/location/usecase"
	metadatarepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/repository"
	metadatatransport "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/transport"
	metadatausecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/usecase"
	outboundorderrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/repository"
	outboundordertransport "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/transport"
	outboundorderusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/outbound_order/usecase"
	partnerrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/partner/repository"
	partnertransport "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/partner/transport"
	partnerusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/partner/usecase"
	pointrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/point/repository"
	pointtransport "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/point/transport"
	pointusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/point/usecase"
	productrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/product/repository"
	producttransport "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/product/transport"
	productusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/product/usecase"
	reporttransport "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/report/transport"
	reportusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/report/usecase"
	storagetransport "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/storage/transport"
	storageusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/storage/usecase"
	systemsettingrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/system_setting/repository"
	systemsettingtransport "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/system_setting/transport"
	systemsettingusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/system_setting/usecase"
	transferrequestrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/transfer_request/repository"
	transferrequesttransport "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/transfer_request/transport"
	transferrequestusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/transfer_request/usecase"
	truckrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/truck/repository"
	trucktransport "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/truck/transport"
	truckusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/truck/usecase"
	unitloadrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/unit_load/repository"
	unitloadtransport "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/unit_load/transport"
	unitloadusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/unit_load/usecase"
	usersettingtransport "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/user_setting/transport"
	usersettingusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/user_setting/usecase"
	warehouserepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/repository"
	warehousetransport "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/transport"
	warehouseusecase "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/warehouse/usecase"
	"github.com/vtuanjsorg/monorepo/libs/go/database"
	"github.com/vtuanjsorg/monorepo/libs/go/kafka"
	"github.com/vtuanjsorg/monorepo/libs/go/logger"
	"github.com/vtuanjsorg/monorepo/libs/go/tracing"
	"github.com/vtuanjsorg/monorepo/libs/gobuf/iam/v1/iamv1connect"
	"github.com/vtuanjsorg/monorepo/libs/gobuf/wms/v1/wmsv1connect"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("config", "error", err)
		os.Exit(1)
	}

	log := logger.New(logger.Options{
		PrintLevel: cfg.Log.PrintLevel,
		FileLevel:  cfg.Log.FileLevel,
		Persist:    cfg.Log.Persistence,
		Dir:        cfg.Log.Dir,
		Color:      cfg.Log.Color,
	})
	defer func() { _ = log.Sync() }()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	shutdown, err := tracing.Init(ctx, tracing.Config{
		ServiceName:  "wms",
		OTLPEnabled:  cfg.OTLPEnabled,
		OTLPEndpoint: cfg.OTLPEndpoint,
		MetricsPort:  cfg.MetricsPort,
	})
	if err != nil {
		log.Fatal(ctx, "failed to init telemetry", err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		shutdown(ctx)
	}()

	// Export Go runtime metrics (GC, heap, goroutines) via the global meter provider.
	if err := runtime.Start(); err != nil {
		log.Fatal(ctx, "runtime metrics", err)
	}

	// IAM client for delegated token validation.
	iamClient := iamv1connect.NewAuthServiceClient(
		&http.Client{},
		cfg.IAMServiceURL,
	)

	// Kafka is optional: when no brokers are configured the publisher stays nil
	// and Kafka-dependent paths are silently skipped.
	var kafkaPublisher kafka.Publisher
	if len(cfg.Kafka.Brokers) > 0 {
		kafkaClient := kafka.New(kafka.Config{Brokers: cfg.Kafka.Brokers})
		pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		if err := kafkaClient.Ping(pingCtx); err != nil {
			cancel()
			log.Fatal(ctx, "kafka: connect", err)
		}
		cancel()
		defer kafkaClient.Close()
		kafkaPublisher = kafkaClient
	}

	// ── Transport (ConnectRPC) ─────────────────────────────────────
	otelInterceptor, err := otelconnect.NewInterceptor()
	if err != nil {
		log.Fatal(ctx, "otelconnect", err)
	}
	// Order is outermost→innermost. NewAuditLogger must run *inner* to the auth
	// interceptor: auth enriches the context (user/org claims via SetAuthClaims)
	// and passes it downward to next, so only interceptors below it observe those
	// claims. The audit interceptor reads cserver.UserIDFromCtx to decide whether
	// to log, so it has to sit after auth or it sees an empty user ID and skips
	// every call.
	opts := []connect.HandlerOption{
		connect.WithInterceptors(otelInterceptor),
		connect.WithInterceptors(middleware.NewRateLimiter(4, 80)),
		buildAuthInterceptor(iamClient, cfg.IAMServiceSecret),
		connect.WithInterceptors(middleware.NewAuditLogger(kafkaPublisher, "wms", log)),
	}

	// Database pool for modules that need DB access.
	pool, err := database.Connect(ctx, &database.Config{URL: cfg.Database.URL})
	if err != nil {
		log.Fatal(ctx, "db pool", err)
	}
	defer pool.Close()

	// Counter
	counterRepo := counterrepo.NewPostgres(pool)
	counterCmd := counterusecase.NewCommand(pool, counterRepo)

	// StorageService
	storageCmd := storageusecase.NewCommand(cfg.S3)
	storageHandler := storagetransport.NewHandler(storageCmd)

	// ProductService (merged: product + product_group)
	productProductRepo := productrepo.NewPostgres(pool)
	productGroupRepo := productrepo.NewProductGroupPostgres(pool)
	productCmd := productusecase.NewCommand(productProductRepo, productGroupRepo, counterCmd)
	productQry := productusecase.NewQuery(pool, productdb.New())
	productHandler := producttransport.NewHandler(productCmd, productQry)

	// WarehouseService (merged: zone + location)
	zoneRepo := warehouserepo.NewZonePostgres(pool)
	locRepo := warehouserepo.NewLocationPostgres(pool)
	warehouseCmd := warehouseusecase.NewCommand(pool, zoneRepo, locRepo, counterCmd)
	warehouseQry := warehouseusecase.NewQuery(pool, warehousedb.New())
	warehouseHandler := warehousetransport.NewHandler(warehouseCmd, warehouseQry)

	// LabelService
	labelRepo := labelrepo.NewPostgres(pool)
	labelCmd := labelusecase.NewCommand(pool, labelRepo, counterCmd)
	labelQry := labelusecase.NewQuery(pool, labeldb.New())
	labelHandler := labeltransport.NewHandler(labelCmd, labelQry)

	// UserSettingService (per-user preferences; caller-scoped)
	userSettingCmd := usersettingusecase.NewCommand(pool)
	userSettingQry := usersettingusecase.NewQuery(pool, usersettingdb.New())
	userSettingHandler := usersettingtransport.NewHandler(userSettingCmd, userSettingQry)

	// SystemSettingService (per-org 3PL carrier credentials)
	systemSettingRepo := systemsettingrepo.NewPostgres(pool)
	systemSettingCmd := systemsettingusecase.NewCommand(pool, systemSettingRepo)
	systemSettingQry := systemsettingusecase.NewQuery(pool, systemsettingdb.New())
	systemSettingHandler := systemsettingtransport.NewHandler(systemSettingCmd, systemSettingQry)

	// LocationService (global VN administrative divisions; read-only, not org-scoped)
	locationQry := locationusecase.NewQuery(pool, locationdb.New())
	locationHandler := locationtransport.NewHandler(locationQry)

	// MetadataService (shared reference data: OMS + WMS + TMS)
	metadataRepo := metadatarepo.NewPostgres(pool)
	metadataCmd := metadatausecase.NewCommand(pool, metadataRepo, counterCmd)
	metadataQry := metadatausecase.NewQuery(pool, metadatadb.New())
	metadataHandler := metadatatransport.NewHandler(metadataCmd, metadataQry)

	// CustomFieldService + CustomFieldMappingService (shared: WMS + TMS).
	// One command owns both aggregates — a custom field write cascades into its
	// mappings, so they share a transaction boundary.
	customFieldRepo := customfieldrepo.NewPostgres(pool)
	customFieldMappingRepo := customfieldrepo.NewMappingPostgres(pool)
	customFieldCmd := customfieldusecase.NewCommand(pool, customFieldRepo, customFieldMappingRepo)
	customFieldQry := customfieldusecase.NewQuery(pool, customfielddb.New())
	customFieldHandler := customfieldtransport.NewHandler(customFieldCmd, customFieldQry)
	customFieldMappingHandler := customfieldtransport.NewMappingHandler(customFieldCmd, customFieldQry)

	// TruckService (TMS fleet master data)
	truckRepo := truckrepo.NewPostgres(pool)
	truckCmd := truckusecase.NewCommand(pool, truckRepo, counterCmd)
	truckQry := truckusecase.NewQuery(pool, truckdb.New())
	truckHandler := trucktransport.NewHandler(truckCmd, truckQry)

	// DriverService (TMS master data; includes the Mobile* self-service RPCs)
	driverRepo := driverrepo.NewPostgres(pool)
	driverCmd := driverusecase.NewCommand(pool, driverRepo, counterCmd)
	driverQry := driverusecase.NewQuery(pool, driverdb.New())
	driverHandler := drivertransport.NewHandler(driverCmd, driverQry)

	// PointService
	pointRepo := pointrepo.NewPostgres(pool)
	pointCmd := pointusecase.NewCommand(pool, pointRepo, counterCmd)
	pointQry := pointusecase.NewQuery(pool, pointdb.New())
	pointHandler := pointtransport.NewHandler(pointCmd, pointQry)

	// UnitLoadService
	ulRepo := unitloadrepo.NewPostgres(pool)
	ulCmd := unitloadusecase.NewCommand(pool, ulRepo, counterCmd)
	ulQry := unitloadusecase.NewQuery(pool)
	unitLoadHandler := unitloadtransport.NewHandler(ulCmd, ulQry)

	// InventoryService (read/calc-only; ledger mutated via internal commands)
	inventoryRepo := inventoryrepo.NewPostgres(pool)
	inventoryCmd := inventoryusecase.NewCommand(pool, inventoryRepo) // ledger primitives reused by inbound/outbound/adjust/transfer
	inventoryQry := inventoryusecase.NewQuery(pool)
	inventoryHandler := inventorytransport.NewHandler(inventoryQry)

	// IamProjectionService (pure proxy — no DB)
	userIAMClient := iamv1connect.NewUserServiceClient(&http.Client{}, cfg.IAMServiceURL)
	roleIAMClient := iamv1connect.NewRoleServiceClient(&http.Client{}, cfg.IAMServiceURL)
	orgIAMClient := iamv1connect.NewOrganizationServiceClient(&http.Client{}, cfg.IAMServiceURL)
	iamProjectionHandler := iamprojectiontransport.NewHandler(userIAMClient, roleIAMClient, orgIAMClient)

	// Attachments (shared helper used by checking and partner)
	attachRepo := attachmentsrepo.NewPostgres()
	attachCmd := attachmentsusecase.NewCommand(pool, attachRepo)

	// PartnerService
	partnerRepo := partnerrepo.NewPostgres(pool)
	partnerCmd := partnerusecase.NewCommand(pool, partnerRepo, counterCmd, attachRepo)
	partnerQry := partnerusecase.NewQuery(pool, partnerdb.New(), attachRepo)
	partnerHandler := partnertransport.NewHandler(partnerCmd, partnerQry)

	// CheckingService
	checkingRepo := checkingrepo.NewPostgres(pool)
	checkingCmd := checkingusecase.NewCommand(pool, checkingRepo, counterCmd, attachCmd)
	checkingQry := checkingusecase.NewQuery(pool, checkingdb.New())
	checkingHandler := checkingtransport.NewHandler(checkingCmd, checkingQry)

	// AdjustRequestService
	adjustRequestRepo := adjustrequestrepo.NewPostgres(pool)
	adjustRequestCmd := adjustrequestusecase.NewCommand(pool, adjustRequestRepo, counterCmd, inventoryCmd)
	adjustRequestQry := adjustrequestusecase.NewQuery(pool, adjustrequestdb.New())
	adjustRequestHandler := adjustrequesttransport.NewHandler(adjustRequestCmd, adjustRequestQry)

	// TransferRequestService
	transferRequestRepo := transferrequestrepo.NewPostgres(pool)
	transferRequestCmd := transferrequestusecase.NewCommand(pool, transferRequestRepo, counterCmd, inventoryCmd)
	transferRequestQry := transferrequestusecase.NewQuery(pool, transferrequestdb.New())
	transferRequestHandler := transferrequesttransport.NewHandler(transferRequestCmd, transferRequestQry)

	// ReportService (read-only; computed live over inventories/inventory_trans)
	reportQry := reportusecase.NewQuery(pool, reportdb.New())
	reportHandler := reporttransport.NewHandler(reportQry)

	// InboundOrderService — no CreateInboundOrder RPC in this wave; orders are
	// created by the future OMS→WMS Kafka consumer (wms-6.1-consumer-oms),
	// which will call inboundOrderCmd.CreateInboundOrder directly.
	inboundOrderRepo := inboundorderrepo.NewPostgres(pool)
	inboundOrderCmd := inboundorderusecase.NewCommand(pool, inboundOrderRepo, counterCmd, attachRepo)
	inboundOrderQry := inboundorderusecase.NewQuery(pool, inboundorderdb.New())
	inboundOrderHandler := inboundordertransport.NewHandler(inboundOrderCmd, inboundOrderQry)

	// OutboundOrderService — no plain CreateOutboundOrder RPC in this wave;
	// orders are created by the future OMS→WMS Kafka consumer
	// (wms-6.1-consumer-oms) or via CreateFromBatchOrder.
	outboundOrderRepo := outboundorderrepo.NewPostgres(pool)
	outboundOrderCmd := outboundorderusecase.NewCommand(pool, outboundOrderRepo, counterCmd, attachRepo)
	outboundOrderQry := outboundorderusecase.NewQuery(pool, outboundorderdb.New())
	outboundOrderHandler := outboundordertransport.NewHandler(outboundOrderCmd, outboundOrderQry)

	mux := http.NewServeMux()

	// Liveness probe: a plain GET so k8s/Docker HTTP probes work without speaking
	// ConnectRPC. It bypasses the auth interceptor chain (those apply per RPC handler).
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	// Readiness probe: reports 503 until the database is reachable.
	mux.HandleFunc("/readyz", func(w http.ResponseWriter, r *http.Request) {
		var ok int
		if err := pool.QueryRow(r.Context(), "SELECT 1").Scan(&ok); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	// StorageService
	path, svc := wmsv1connect.NewStorageServiceHandler(storageHandler, opts...)
	mux.Handle(path, svc)

	// WarehouseService
	path, svc = wmsv1connect.NewWarehouseServiceHandler(warehouseHandler, opts...)
	mux.Handle(path, svc)

	// ProductService
	path, svc = wmsv1connect.NewProductServiceHandler(productHandler, opts...)
	mux.Handle(path, svc)

	// LabelService
	path, svc = wmsv1connect.NewLabelServiceHandler(labelHandler, opts...)
	mux.Handle(path, svc)

	// MetadataService
	path, svc = wmsv1connect.NewMetadataServiceHandler(metadataHandler, opts...)
	mux.Handle(path, svc)

	// LocationService
	path, svc = wmsv1connect.NewLocationServiceHandler(locationHandler, opts...)
	mux.Handle(path, svc)

	// UserSettingService
	path, svc = wmsv1connect.NewUserSettingServiceHandler(userSettingHandler, opts...)
	mux.Handle(path, svc)

	// CustomFieldService
	path, svc = wmsv1connect.NewCustomFieldServiceHandler(customFieldHandler, opts...)
	mux.Handle(path, svc)

	// CustomFieldMappingService
	path, svc = wmsv1connect.NewCustomFieldMappingServiceHandler(customFieldMappingHandler, opts...)
	mux.Handle(path, svc)

	// SystemSettingService
	path, svc = wmsv1connect.NewSystemSettingServiceHandler(systemSettingHandler, opts...)
	mux.Handle(path, svc)

	// TruckService
	path, svc = wmsv1connect.NewTruckServiceHandler(truckHandler, opts...)
	mux.Handle(path, svc)

	// DriverService
	path, svc = wmsv1connect.NewDriverServiceHandler(driverHandler, opts...)
	mux.Handle(path, svc)

	// PointService
	path, svc = wmsv1connect.NewPointServiceHandler(pointHandler, opts...)
	mux.Handle(path, svc)

	// UnitLoadService
	path, svc = wmsv1connect.NewUnitLoadServiceHandler(unitLoadHandler, opts...)
	mux.Handle(path, svc)

	// InventoryService
	path, svc = wmsv1connect.NewInventoryServiceHandler(inventoryHandler, opts...)
	mux.Handle(path, svc)

	// IamProjectionService
	path, svc = wmsv1connect.NewIamProjectionServiceHandler(iamProjectionHandler, opts...)
	mux.Handle(path, svc)

	// PartnerService
	path, svc = wmsv1connect.NewPartnerServiceHandler(partnerHandler, opts...)
	mux.Handle(path, svc)

	// CheckingService
	path, svc = wmsv1connect.NewCheckingServiceHandler(checkingHandler, opts...)
	mux.Handle(path, svc)

	// AdjustRequestService
	path, svc = wmsv1connect.NewAdjustRequestServiceHandler(adjustRequestHandler, opts...)
	mux.Handle(path, svc)

	// TransferRequestService
	path, svc = wmsv1connect.NewTransferRequestServiceHandler(transferRequestHandler, opts...)
	mux.Handle(path, svc)

	// ReportService
	path, svc = wmsv1connect.NewReportServiceHandler(reportHandler, opts...)
	mux.Handle(path, svc)

	// InboundOrderService
	path, svc = wmsv1connect.NewInboundOrderServiceHandler(inboundOrderHandler, opts...)
	mux.Handle(path, svc)

	// OutboundOrderService
	path, svc = wmsv1connect.NewOutboundOrderServiceHandler(outboundOrderHandler, opts...)
	mux.Handle(path, svc)

	handler := middleware.Chain(mux,
		middleware.RequestID,
		middleware.Locale,
		middleware.NewErrorHandler(log),
		middleware.SecureHeaders,
		middleware.CORS(cfg.Server.AllowedOrigins...),
	)

	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}
	srv.Protocols = new(http.Protocols)
	srv.Protocols.SetHTTP1(true)
	srv.Protocols.SetUnencryptedHTTP2(true)

	go func() {
		log.Info(ctx, "listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(ctx, "server", err)
		}
	}()

	<-ctx.Done()

	shutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutCtx)
	log.Info(ctx, "shutdown complete")
}
