package backup

import (
	"crypto/ecdh"
	"crypto/hpke"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

const (
	chunkSize = 1 << 20
	info      = "howzat backup v1"
)

var (
	more = []byte("more")
	last = []byte("last")

	ErrDamaged = errors.New("this backup is damaged or was made for another key")
)

func NewKeys() (public, private string, err error) {
	key, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return "", "", err
	}
	return base64.StdEncoding.EncodeToString(key.PublicKey().Bytes()), base64.StdEncoding.EncodeToString(key.Bytes()), nil
}

func publicKey(text string) (hpke.PublicKey, error) {
	b, err := base64.StdEncoding.DecodeString(text)
	if err != nil {
		return nil, fmt.Errorf("BACKUP_PUBLIC_KEY: %w", err)
	}
	return hpke.DHKEM(ecdh.X25519()).NewPublicKey(b)
}

func privateKey(text string) (hpke.PrivateKey, error) {
	b, err := base64.StdEncoding.DecodeString(text)
	if err != nil {
		return nil, fmt.Errorf("BACKUP_PRIVATE_KEY: %w", err)
	}
	return hpke.DHKEM(ecdh.X25519()).NewPrivateKey(b)
}

func Seal(out io.Writer, in io.Reader, key string) error {
	to, err := publicKey(key)
	if err != nil {
		return err
	}
	enc, sender, err := hpke.NewSender(to, hpke.HKDFSHA256(), hpke.AES256GCM(), []byte(info))
	if err != nil {
		return err
	}
	if err := writePart(out, enc); err != nil {
		return err
	}
	chunk := make([]byte, chunkSize)
	for {
		n, readErr := io.ReadFull(in, chunk)
		label := more
		if errors.Is(readErr, io.EOF) || errors.Is(readErr, io.ErrUnexpectedEOF) {
			label = last
		} else if readErr != nil {
			return readErr
		}
		sealed, err := sender.Seal(label, chunk[:n])
		if err != nil {
			return err
		}
		if err := writePart(out, sealed); err != nil {
			return err
		}
		if label[0] == last[0] {
			return nil
		}
	}
}

func Unseal(out io.Writer, in io.Reader, key string) error {
	from, err := privateKey(key)
	if err != nil {
		return err
	}
	enc, err := readPart(in)
	if err != nil {
		return err
	}
	recipient, err := hpke.NewRecipient(enc, from, hpke.HKDFSHA256(), hpke.AES256GCM(), []byte(info))
	if err != nil {
		return ErrDamaged
	}
	part, err := readPart(in)
	for err == nil {
		next, nextErr := readPart(in)
		label := more
		if errors.Is(nextErr, io.EOF) {
			label = last
		}
		plain, openErr := recipient.Open(label, part)
		if openErr != nil {
			return ErrDamaged
		}
		if _, err := out.Write(plain); err != nil {
			return err
		}
		if errors.Is(nextErr, io.EOF) {
			return nil
		}
		part, err = next, nextErr
	}
	if errors.Is(err, io.EOF) {
		return ErrDamaged
	}
	return err
}

func writePart(out io.Writer, part []byte) error {
	if err := binary.Write(out, binary.BigEndian, uint32(len(part))); err != nil {
		return err
	}
	_, err := out.Write(part)
	return err
}

func readPart(in io.Reader) ([]byte, error) {
	var size uint32
	if err := binary.Read(in, binary.BigEndian, &size); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, io.EOF
		}
		return nil, ErrDamaged
	}
	if size > 2*chunkSize {
		return nil, ErrDamaged
	}
	part := make([]byte, size)
	if _, err := io.ReadFull(in, part); err != nil {
		return nil, ErrDamaged
	}
	return part, nil
}
