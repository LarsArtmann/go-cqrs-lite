package encryption

import (
	"errors"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
)

// encryptEvent encrypts a single event's payload. Returns the event unchanged
// if the payload is empty. Shared by both EncryptMiddleware and EncryptedStore.
func encryptEvent(evt event.Event, enc Encrypter, keyID KeyID) (event.Event, error) {
	payload := event.PayloadReadOnly(evt)
	if len(payload) == 0 {
		return evt, nil
	}

	ciphertext, err := enc.Encrypt(payload)
	if err != nil {
		return nil, errorfamily.WrapInfrastructure(
			err,
			"encryption.encrypt_event",
			"encrypt event "+string(evt.Type()),
		)
	}

	var attachOpts []AttachOption

	alg := detectAlgorithm(enc)
	if !alg.IsZero() {
		attachOpts = append(attachOpts, func(c *attachConfig) { c.algorithm = alg })
	}

	if !keyID.IsZero() {
		attachOpts = append(attachOpts, WithKeyID(keyID))
	}

	clone, err := AttachEncryption(evt, ciphertext, attachOpts...)
	if err != nil {
		return nil, errorfamily.WrapInfrastructure(
			err,
			"encryption.attach_ciphertext",
			"attach ciphertext to event "+string(evt.Type()),
		)
	}

	return clone, nil
}

// decryptEvent decrypts a single event. Returns the event unchanged if it
// has no ciphertext metadata. A damaged marker is an error: passing the event
// on would hand still-encrypted bytes to the caller as if they were plaintext.
// Shared by both DecryptMiddleware and EncryptedStore.
func decryptEvent(evt event.Event, dec Decrypter) (event.Event, error) {
	ciphertext, err := ExtractCiphertext(evt)
	if err != nil {
		if errors.Is(err, ErrNilCiphertext) {
			return evt, nil //nolint:nilerr // empty payload passthrough is intentional
		}

		return nil, errorfamily.WrapCorruption(
			err,
			"encryption.decrypt_event_marker",
			"read ciphertext marker of event "+string(evt.Type()),
		)
	}

	plaintext, err := dec.Decrypt(ciphertext)
	if err != nil {
		return nil, errorfamily.WrapInfrastructure(
			err,
			"encryption.decrypt_event",
			"decrypt event "+string(evt.Type()),
		)
	}

	md := evt.Metadata()
	delete(md.Custom, MetadataKey)
	delete(md.Custom, AlgorithmKey)
	delete(md.Custom, KeyIDKey)

	//cqrs-lint:ignore(A014) library code or intentional pattern
	plainEvt, err := event.New(
		evt.Type(),
		evt.StreamID(),
		evt.StreamType(),
		evt.Version(),
		plaintext,
		event.WithEventID(evt.ID()),
		event.WithOccurredAt(evt.OccurredAt()),
		event.WithSchemaVersion(evt.SchemaVersion()),
		event.WithEncoding(evt.Encoding()),
		event.WithMetadata(md),
	)
	if err != nil {
		return nil, errorfamily.WrapInfrastructure(
			err,
			"encryption.rebuild_event",
			"rebuild decrypted event "+string(evt.Type()),
		)
	}

	return plainEvt, nil
}
