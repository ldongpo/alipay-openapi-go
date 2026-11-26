package integration

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"math/big"
	"net/http"
	"testing"
	"time"

	"github.com/ldongpo/alipay-openapi-go"
)

// makeCertificate 构造带有可预测签发者和序列号的测试证书。
func makeCertificate(t *testing.T, serial int64, key *rsa.PrivateKey) *x509.Certificate {
	t.Helper()
	template := &x509.Certificate{
		SerialNumber: big.NewInt(serial),
		Subject:      pkix.Name{Country: []string{"CN"}, Organization: []string{"Example, Inc."}, CommonName: "Example 支付"},
		NotBefore:    time.Unix(0, 0).UTC(), NotAfter: time.Unix(1<<31, 0).UTC(),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		BasicConstraintsValid: true, IsCA: true,
	}
	encoded, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	certificates, err := alipay.ParseCertificates(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: encoded}))
	if err != nil || len(certificates) != 1 {
		t.Fatalf("could not parse certificate: %v", err)
	}
	return certificates[0]
}

// TestCertificateMode 覆盖根证书请求头、签名用应用证书序列号及支付宝证书轮换。
func TestCertificateMode(t *testing.T) {
	merchant, oldAlipay, newAlipay := testKey(t), testKey(t), testKey(t)
	appCert := makeCertificate(t, 123, merchant)
	first := makeCertificate(t, 21, oldAlipay)
	second := makeCertificate(t, 22, newAlipay)
	encoded := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: first.Raw})
	encoded = append(encoded, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: second.Raw})...)
	roots, err := alipay.ParseCertificates(encoded)
	if err != nil || len(roots) != 2 {
		t.Fatalf("failed to parse root bundle: %v", err)
	}

	// Java X500Principal.RFC2253 的顺序与转义规则也用于证书序列号。
	issuer := `CN=Example 支付,O=Example\, Inc.,C=CN`
	sum := md5.Sum([]byte(issuer + "123"))
	serial, err := alipay.CertificateSN(appCert)
	if err != nil || serial != hex.EncodeToString(sum[:]) {
		t.Fatalf("wrong certificate serial: %s %v", serial, err)
	}
	root1SN, _ := alipay.CertificateSN(first)
	root2SN, _ := alipay.CertificateSN(second)
	const body = "{}"
	headers := signedHeaders(newAlipay, body)
	headers.Set("Alipay-Sn", root2SN)
	var sent http.Header
	client := requireClient(t, alipay.Config{
		AppID: "test", PrivateKey: merchant,
		Certificates: &alipay.CertificateConfig{AppCertificate: appCert, AlipayCertificates: roots, RootCertificates: roots},
		HTTPClient: &http.Client{Transport: transportFunc(func(req *http.Request) (*http.Response, error) {
			sent = req.Header.Clone()
			return fakeResponse(http.StatusOK, headers, body), nil
		})},
	})
	if _, err := client.Do(context.Background(), alipay.Request{Method: http.MethodGet, Path: "/v3/test"}, nil); err != nil {
		t.Fatal(err)
	}
	if sent.Get("Alipay-Root-Cert-Sn") != root1SN+"_"+root2SN ||
		!bytes.Contains([]byte(sent.Get("Authorization")), []byte(",app_cert_sn="+serial+",")) {
		t.Fatal("missing certificate mode request headers")
	}
	if err := client.VerifyResponse(headers, []byte("{}")); err != nil {
		t.Fatal(err)
	}
	headers.Set("Alipay-Sn", root1SN)
	if err := client.VerifyResponse(headers, []byte("{}")); !errors.Is(err, alipay.ErrInvalidSignature) {
		t.Fatalf("wrong serial unexpectedly accepted: %v", err)
	}
	headers.Del("Alipay-Sn")
	if err := client.VerifyResponse(headers, []byte("{}")); !errors.Is(err, alipay.ErrInvalidSignature) {
		t.Fatalf("missing serial with multiple certificates unexpectedly accepted: %v", err)
	}
	if _, err := alipay.NewClient(alipay.Config{AppID: "test", PrivateKey: oldAlipay,
		Certificates: &alipay.CertificateConfig{AppCertificate: appCert, AlipayCertificates: roots, RootCertificates: roots}}); err == nil {
		t.Fatal("mismatched app certificate was accepted")
	}
}

// TestParseKeys 验证控制台 Base64 和常见的 RSA PEM 格式。
func TestParseKeys(t *testing.T) {
	key := testKey(t)
	pkcs8, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	for _, data := range [][]byte{
		[]byte(base64.StdEncoding.EncodeToString(pkcs8)),
		pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)}),
	} {
		parsed, err := alipay.ParsePrivateKey(data)
		if err != nil || !parsed.Equal(key) {
			t.Fatalf("invalid private key parse: %v", err)
		}
	}
	public, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := alipay.ParsePublicKey(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: public}))
	if err != nil || !parsed.Equal(&key.PublicKey) {
		t.Fatalf("invalid public key parse: %v", err)
	}
	if _, err := alipay.ParsePrivateKey(public); err == nil {
		t.Fatal("accepted a public key as a private key")
	}
}
