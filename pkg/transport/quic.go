// pkg/transport/quic.go
package transport

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"io"
	"math/big"
	"net"
	"sync"
	"time"

	"github.com/quic-go/quic-go"
	"github.com/sirupsen/logrus"
	"github.com/sayeed-h/quicsync/pkg/config"
	"github.com/sayeed-h/quicsync/pkg/types"
)

type QUICServer struct {
	listener quic.Listener
	config   config.QUICConfig
	logger   *logrus.Logger
	handlers map[string]StreamHandler
	mu       sync.RWMutex
}

type QUICClient struct {
	conn   quic.Connection
	config config.QUICConfig
	logger *logrus.Logger
}

type StreamHandler func(stream quic.Stream)

func NewQUICServer(cfg config.QUICConfig, logger *logrus.Logger) (*QUICServer, error) {
	tlsConfig, err := generateTLSConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to generate TLS config: %w", err)
	}

	quicConfig := &quic.Config{
		MaxIncomingStreams: int64(cfg.MaxStreamCount),
		KeepAlivePeriod:   cfg.KeepAlive,
		HandshakeIdleTimeout: cfg.HandshakeTimeout,
	}

	listener, err := quic.ListenAddr(cfg.ListenAddr, tlsConfig, quicConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to start QUIC listener: %w", err)
	}

	server := &QUICServer{
		listener: listener,
		config:   cfg,
		logger:   logger,
		handlers: make(map[string]StreamHandler),
	}

	return server, nil
}

func (s *QUICServer) RegisterHandler(streamType string, handler StreamHandler) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.handlers[streamType] = handler
}

func (s *QUICServer) Start(ctx context.Context) error {
	s.logger.Infof("QUIC server listening on %s", s.config.ListenAddr)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			conn, err := s.listener.Accept(ctx)
			if err != nil {
				s.logger.Errorf("Failed to accept QUIC connection: %v", err)
				continue
			}

			go s.handleConnection(ctx, conn)
		}
	}
}

func (s *QUICServer) handleConnection(ctx context.Context, conn quic.Connection) {
	s.logger.Infof("New QUIC connection from %s", conn.RemoteAddr())

	for {
		stream, err := conn.AcceptStream(ctx)
		if err != nil {
			s.logger.Errorf("Failed to accept stream: %v", err)
			return
		}

		go s.handleStream(stream)
	}
}

func (s *QUICServer) handleStream(stream quic.Stream) {
	defer stream.Close()

	// Read stream type header
	streamType := make([]byte, 32)
	n, err := stream.Read(streamType)
	if err != nil {
		s.logger.Errorf("Failed to read stream type: %v", err)
		return
	}

	streamTypeStr := string(streamType[:n])
	
	s.mu.RLock()
	handler, exists := s.handlers[streamTypeStr]
	s.mu.RUnlock()

	if !exists {
		s.logger.Warnf("No handler for stream type: %s", streamTypeStr)
		return
	}

	handler(stream)
}

func (s *QUICServer) Close() error {
	return s.listener.Close()
}

func NewQUICClient(cfg config.QUICConfig, logger *logrus.Logger) *QUICClient {
	return &QUICClient{
		config: cfg,
		logger: logger,
	}
}

func (c *QUICClient) Connect(ctx context.Context, addr string) error {
	tlsConfig := &tls.Config{
		InsecureSkipVerify: true, // For demo purposes
		NextProtos:         []string{"quicsync"},
	}

	quicConfig := &quic.Config{
		MaxIncomingStreams: int64(c.config.MaxStreamCount),
		KeepAlivePeriod:   c.config.KeepAlive,
	}

	conn, err := quic.DialAddr(ctx, addr, tlsConfig, quicConfig)
	if err != nil {
		return fmt.Errorf("failed to connect to %s: %w", addr, err)
	}

	c.conn = conn
	c.logger.Infof("Connected to QUIC server at %s", addr)
	return nil
}

func (c *QUICClient) SendBatch(ctx context.Context, batch types.ReplicationBatch) error {
	if c.conn == nil {
		return fmt.Errorf("not connected")
	}

	stream, err := c.conn.OpenStreamSync(ctx)
	if err != nil {
		return fmt.Errorf("failed to open stream: %w", err)
	}
	defer stream.Close()

	// Write stream type header
	if _, err := stream.Write([]byte("replication_batch")); err != nil {
		return fmt.Errorf("failed to write stream type: %w", err)
	}

	// Send the batch data
	data, err := batch.ToJSON()
	if err != nil {
		return fmt.Errorf("failed to serialize batch: %w", err)
	}

	if _, err := stream.Write(data); err != nil {
		return fmt.Errorf("failed to write batch data: %w", err)
	}

	return nil
}

func (c *QUICClient) Close() error {
	if c.conn != nil {
		return c.conn.CloseWithError(0, "client closing")
	}
	return nil
}

// Generate self-signed certificate for demo purposes
func generateTLSConfig() (*tls.Config, error) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, err
	}

	template := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject: pkix.Name{
			Organization: []string{"QuicSync"},
		},
		NotBefore: time.Now(),
		NotAfter:  time.Now().Add(365 * 24 * time.Hour),

		KeyUsage:              x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
	}

	template.IPAddresses = append(template.IPAddresses, net.ParseIP("127.0.0.1"))
	template.IPAddresses = append(template.IPAddresses, net.ParseIP("::1"))

	certDER, err := x509.CreateCertificate(rand.Reader, &template, &template, &key.PublicKey, key)
	if err != nil {
		return nil, err
	}

	keyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(key),
	})
	certPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: certDER,
	})

	tlsCert, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		return nil, err
	}

	return &tls.Config{
		Certificates: []tls.Certificate{tlsCert},
		NextProtos:   []string{"quicsync"},
	}, nil
}

// Helper function to handle replication batch streams
func HandleReplicationBatch(logger *logrus.Logger, processor func(types.ReplicationBatch)) StreamHandler {
	return func(stream quic.Stream) {
		data, err := io.ReadAll(stream)
		if err != nil {
			logger.Errorf("Failed to read batch data: %v", err)
			return
		}

		var batch types.ReplicationBatch
		if err := batch.FromJSON(data); err != nil {
			logger.Errorf("Failed to deserialize batch: %v", err)
			return
		}

		processor(batch)
	}
}