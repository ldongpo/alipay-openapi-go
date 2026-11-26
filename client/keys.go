package client

import (
	"bytes"
	"crypto/md5" // 支付宝用 MD5 派生证书标识符，RSA 签名与验签使用 SHA-256。
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"strings"
)

// ParsePrivateKey 解析 RSA 私钥，支持 PKCS#8 和 PKCS#1 的 PEM、DER 或 Base64。
func ParsePrivateKey(data []byte) (*rsa.PrivateKey, error) {
	der, err := keyDER(data)
	if err != nil {
		return nil, err
	}
	if parsed, err := x509.ParsePKCS8PrivateKey(der); err == nil {
		if key, ok := parsed.(*rsa.PrivateKey); ok {
			return key, nil
		}
		return nil, errors.New("alipay: private key is not RSA")
	}
	if key, err := x509.ParsePKCS1PrivateKey(der); err == nil {
		return key, nil
	}
	return nil, errors.New("alipay: invalid RSA private key")
}

// ParsePublicKey 解析支付宝 RSA 公钥，支持 PKIX 和 PKCS#1 的 PEM、DER 或 Base64。
func ParsePublicKey(data []byte) (*rsa.PublicKey, error) {
	der, err := keyDER(data)
	if err != nil {
		return nil, err
	}
	if parsed, err := x509.ParsePKIXPublicKey(der); err == nil {
		if key, ok := parsed.(*rsa.PublicKey); ok {
			return key, nil
		}
		return nil, errors.New("alipay: public key is not RSA")
	}
	if key, err := x509.ParsePKCS1PublicKey(der); err == nil {
		return key, nil
	}
	return nil, errors.New("alipay: invalid RSA public key")
}

// keyDER 将单个密钥文件或支付宝控制台复制的 Base64 内容转换为 DER。
func keyDER(data []byte) ([]byte, error) {
	if len(data) > 0 && data[0] == 0x30 {
		return data, nil
	}
	data = bytes.TrimSpace(data)
	if bytes.HasPrefix(data, []byte("-----BEGIN ")) {
		block, rest := pem.Decode(data)
		if block == nil || len(bytes.TrimSpace(rest)) > 0 || len(block.Headers) > 0 {
			return nil, errors.New("alipay: expected a single unencrypted PEM key")
		}
		return block.Bytes, nil
	}
	encoded := strings.Join(strings.Fields(string(data)), "")
	if encoded == "" {
		return nil, errors.New("alipay: key is empty")
	}
	der, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, errors.New("alipay: invalid Base64 key")
	}
	return der, nil
}

// validRSAKey 检查签名协议所需的 RSA 公钥参数。
func validRSAKey(key *rsa.PublicKey) bool {
	return key != nil && key.N != nil && key.N.Sign() == 1 && key.N.BitLen() >= 2048 &&
		key.E >= 3 && key.E <= 1<<31-1 && key.E%2 == 1
}

// CertificateConfig 包含公钥证书模式所需的三类证书。
// AlipayCertificates 可同时提供多张已取得的支付宝公钥证书，用于轮换期间验签。
type CertificateConfig struct {
	AppCertificate     *x509.Certificate
	AlipayCertificates []*x509.Certificate
	RootCertificates   []*x509.Certificate
}

// ParseCertificates 解析 DER 证书或包含一张或多张证书的 PEM 文件。
func ParseCertificates(data []byte) ([]*x509.Certificate, error) {
	if len(data) > 0 && data[0] == 0x30 {
		return x509.ParseCertificates(data)
	}
	var certificates []*x509.Certificate
	data = bytes.TrimSpace(data)
	for len(data) > 0 {
		if !bytes.HasPrefix(data, []byte("-----BEGIN CERTIFICATE-----")) {
			return nil, errors.New("alipay: invalid certificate PEM")
		}
		block, rest := pem.Decode(data)
		if block == nil || block.Type != "CERTIFICATE" {
			return nil, errors.New("alipay: invalid certificate PEM")
		}
		certificate, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("alipay: parse certificate: %w", err)
		}
		certificates = append(certificates, certificate)
		data = bytes.TrimSpace(rest)
	}
	if len(certificates) == 0 {
		return nil, errors.New("alipay: expected at least one certificate")
	}
	return certificates, nil
}

// configureCertificates 校验应用证书和私钥对应关系，并生成网关所需的序列号。
func (c *Client) configureCertificates(config *CertificateConfig) error {
	if config.AppCertificate == nil {
		return errors.New("alipay: app certificate is required")
	}
	publicKey, ok := config.AppCertificate.PublicKey.(*rsa.PublicKey)
	if !ok || !validRSAKey(publicKey) || !publicKey.Equal(&c.privateKey.PublicKey) {
		return errors.New("alipay: app certificate does not match the private key")
	}
	appSN, err := CertificateSN(config.AppCertificate)
	if err != nil {
		return fmt.Errorf("alipay: app certificate: %w", err)
	}
	var roots []string
	for _, certificate := range config.RootCertificates {
		if certificate == nil {
			return errors.New("alipay: nil root certificate")
		}
		if !rsaIssued(certificate) {
			continue
		}
		sn, err := CertificateSN(certificate)
		if err != nil {
			return fmt.Errorf("alipay: root certificate: %w", err)
		}
		roots = append(roots, sn)
	}
	if len(roots) == 0 {
		return errors.New("alipay: at least one RSA-signed root certificate is required")
	}
	keys := make(map[string]*rsa.PublicKey, len(config.AlipayCertificates))
	for _, certificate := range config.AlipayCertificates {
		sn, err := CertificateSN(certificate)
		if err != nil {
			return fmt.Errorf("alipay: Alipay certificate: %w", err)
		}
		publicKey, ok := certificate.PublicKey.(*rsa.PublicKey)
		if !ok || !validRSAKey(publicKey) {
			return errors.New("alipay: the Alipay certificate must contain an RSA key of at least 2048 bits")
		}
		if existing := keys[sn]; existing != nil && !existing.Equal(publicKey) {
			return errors.New("alipay: conflicting Alipay certificate serials")
		}
		keys[sn] = publicKey
	}
	if len(keys) == 0 {
		return errors.New("alipay: at least one Alipay public certificate is required")
	}
	c.appCertSN, c.rootCertSN, c.alipayCertKeys = appSN, strings.Join(roots, "_"), keys
	return nil
}

// rsaIssued 判断证书签名算法是否位于官方规则使用的 PKCS#1 OID 分支。
func rsaIssued(certificate *x509.Certificate) bool {
	var envelope struct {
		TBS       asn1.RawValue
		Algorithm pkix.AlgorithmIdentifier
		Signature asn1.BitString
	}
	rest, err := asn1.Unmarshal(certificate.Raw, &envelope)
	return err == nil && len(rest) == 0 && strings.HasPrefix(envelope.Algorithm.Algorithm.String(), "1.2.840.113549.1.1.")
}

type issuerRDNSET []struct {
	OID   asn1.ObjectIdentifier
	Value asn1.RawValue
}

var issuerKeywords = map[string]string{
	"2.5.4.3": "CN", "2.5.4.6": "C", "2.5.4.7": "L", "2.5.4.8": "ST",
	"2.5.4.9": "STREET", "2.5.4.10": "O", "2.5.4.11": "OU",
	"0.9.2342.19200300.100.1.1": "UID", "0.9.2342.19200300.100.1.25": "DC",
}

// CertificateSN 计算支付宝协议的证书标识符，兼容官方 Java SDK 的 RFC 2253 签发者格式。
func CertificateSN(certificate *x509.Certificate) (string, error) {
	if certificate == nil || certificate.SerialNumber == nil || len(certificate.RawIssuer) == 0 {
		return "", errors.New("alipay: incomplete certificate")
	}
	var rdns []issuerRDNSET
	rest, err := asn1.Unmarshal(certificate.RawIssuer, &rdns)
	if err != nil || len(rest) != 0 {
		return "", errors.New("alipay: invalid certificate issuer")
	}
	groups := make([]string, 0, len(rdns))
	for i := len(rdns) - 1; i >= 0; i-- {
		group := make([]string, 0, len(rdns[i]))
		for _, attribute := range rdns[i] {
			oid := attribute.OID.String()
			var value string
			keyword := issuerKeywords[oid]
			if keyword == "" {
				group = append(group, oid+"=#"+hex.EncodeToString(attribute.Value.FullBytes))
				continue
			}
			switch attribute.Value.Tag {
			case asn1.TagUTF8String, asn1.TagPrintableString, asn1.TagT61String, asn1.TagIA5String, asn1.TagBMPString, 27:
				rest, err := asn1.Unmarshal(attribute.Value.FullBytes, &value)
				if err == nil && len(rest) == 0 {
					group = append(group, keyword+"="+escapeDN(value))
					continue
				}
			}
			group = append(group, keyword+"=#"+hex.EncodeToString(attribute.Value.FullBytes))
		}
		groups = append(groups, strings.Join(group, "+"))
	}
	digest := md5.Sum([]byte(strings.Join(groups, ",") + certificate.SerialNumber.String()))
	return hex.EncodeToString(digest[:]), nil
}

// escapeDN 按 RFC 2253 转义用于计算证书序列号的签发者属性值。
func escapeDN(value string) string {
	var escaped strings.Builder
	prefix := len(value) - len(strings.TrimLeft(value, " \r"))
	suffix := len(strings.TrimRight(value, " \r"))
	for index, char := range value {
		switch {
		case char == 0:
			escaped.WriteString(`\00`)
			continue
		case strings.ContainsRune(`,=+<>#;"\`, char), index < prefix, index >= suffix:
			escaped.WriteByte('\\')
		}
		escaped.WriteRune(char)
	}
	return escaped.String()
}
