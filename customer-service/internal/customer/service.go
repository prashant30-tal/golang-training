
package customer

import (
    "context"
    "errors"
    "fmt"
    "net/mail"
    "strings"

    "golang.org/x/crypto/bcrypt"
)

var (
    ErrInvalidInput       = errors.New("invalid input")
    ErrInvalidCredentials = errors.New("invalid credentials")
)

type Service struct {
    store Store
}

func NewService(store Store) *Service {
    return &Service{
        store: store,
    }
}

func normalizeEmail(raw string) (string, error) {
    email := strings.ToLower(strings.TrimSpace(raw))

    parsed, err := mail.ParseAddress(email)
    if err != nil || parsed.Address != email {
        return "", ErrInvalidInput
    }

    return email, nil
}

func (s *Service) Register(
    ctx context.Context,
    req RegisterRequest,
) (*Customer, error) {

    name := strings.TrimSpace(req.Name)

    email, err := normalizeEmail(req.Email)
    if err != nil {
        return nil, err
    }

    if name == "" ||
        len(name) > 100 ||
        len(email) > 255 ||
        len(req.Password) < 8 ||
        len([]byte(req.Password)) > 72 {
        return nil, ErrInvalidInput
    }

    // Never store the plain-text password.
    passwordHash, err := bcrypt.GenerateFromPassword(
        []byte(req.Password),
        bcrypt.DefaultCost,
    )

    if err != nil {
        return nil, fmt.Errorf("hash customer password: %w", err)
    }

    customer := &Customer{
        Name:         name,
        Email:        email,
        PasswordHash: string(passwordHash),
    }

    if err := s.store.Create(ctx, customer); err != nil {
        return nil, err
    }

    return customer, nil
}

func (s *Service) Authenticate(
    ctx context.Context,
    req LoginRequest,
) (*Customer, error) {

    email, err := normalizeEmail(req.Email)
    if err != nil ||
        req.Password == "" ||
        len([]byte(req.Password)) > 72 {
        return nil, ErrInvalidCredentials
    }

    customer, err := s.store.FindByEmail(ctx, email)

    if err != nil {
        if errors.Is(err, ErrNotFound) {
            return nil, ErrInvalidCredentials
        }

        return nil, err
    }

    err = bcrypt.CompareHashAndPassword(
        []byte(customer.PasswordHash),
        []byte(req.Password),
    )

    if err != nil {
        return nil, ErrInvalidCredentials
    }

    return customer, nil
}

func (s *Service) GetByID(
    ctx context.Context,
    id uint64,
) (*Customer, error) {

    return s.store.FindByID(ctx, id)
}
