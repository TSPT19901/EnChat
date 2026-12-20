// Optional learning tool: creates a self-signed certificate for LOCAL HTTPS/WSS.
// Browsers will warn because the certificate is not signed by a trusted CA.
package main

import (
    "crypto/ecdsa"
    "crypto/elliptic"
    "crypto/rand"
    "crypto/x509"
    "crypto/x509/pkix"
    "encoding/pem"
    "log"
    "math/big"
    "net"
    "os"
    "path/filepath"
    "time"
)

func main() {
    if err := os.MkdirAll(".local", 0700); err != nil {
        log.Fatal(err)
    }
    priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
    if err != nil {
        log.Fatal(err)
    }
    serialLimit := new(big.Int).Lsh(big.NewInt(1), 128)
    serial, err := rand.Int(rand.Reader, serialLimit)
    if err != nil {
        log.Fatal(err)
    }
    cert := x509.Certificate{
        SerialNumber: serial,
        Subject:      pkix.Name{CommonName: "localhost"},
        NotBefore:    time.Now().Add(-time.Hour),
        NotAfter:     time.Now().AddDate(1, 0, 0),
        KeyUsage:     x509.KeyUsageDigitalSignature,
        ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
        DNSNames:     []string{"localhost"},
        IPAddresses:  []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")},
    }
    der, err := x509.CreateCertificate(rand.Reader, &cert, &cert, &priv.PublicKey, priv)
    if err != nil {
        log.Fatal(err)
    }
    keyDER, err := x509.MarshalECPrivateKey(priv)
    if err != nil {
        log.Fatal(err)
    }
    write := func(name, blockType string, data []byte, mode os.FileMode) {
        file, err := os.OpenFile(filepath.Join(".local", name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
        if err != nil {
            log.Fatal(err, "; certificates already exist? Remove the old LOCAL cert/key pair first")
        }
        if err := pem.Encode(file, &pem.Block{Type: blockType, Bytes: data}); err != nil {
            file.Close()
            log.Fatal(err)
        }
        if err := file.Close(); err != nil {
            log.Fatal(err)
        }
    }
    write("localhost.crt", "CERTIFICATE", der, 0644)
    write("localhost.key", "EC PRIVATE KEY", keyDER, 0600)
    log.Print("Created .local/localhost.crt and .local/localhost.key for local HTTPS/WSS demo")
    log.Print("Browsers will show a certificate warning. This certificate is for local education only.")
}
