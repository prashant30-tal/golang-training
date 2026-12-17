
package auth

import (
    "errors"
    "time"

    "github.com/golang-jwt/jwt/v5"
)

type Claims struct {
    CustomerID uint64 `json:"customer_id"`
    jwt.RegisteredClaims
}

type TokenService struct {
    secret []byte
    issuer string
    ttl    time.Duration
}

func NewTokenService(
    secret string,
    issuer string,
    ttl time.Duration,
) (*TokenService, error) {

    if len(secret) < 32 {
        return nil, errors.New("JWT secret must be at least 32 characters")
    }

    if issuer == "" {
        return nil, errors.New("JWT issuer is required")
    }

    if ttl <= 0 {
        return nil, errors.New("JWT TTL must be positive")
    }

    return &TokenService{
        secret: []byte(secret),
        issuer: issuer,
        ttl:    ttl,
    }, nil
}

func (s *TokenService) Generate(customerID uint64) (string, error) {
    now := time.Now()

    claims := Claims{
        CustomerID: customerID,
        RegisteredClaims: jwt.RegisteredClaims{
            Issuer:    s.issuer,
            Subject:   "customer",
            IssuedAt:  jwt.NewNumericDate(now),
            ExpiresAt: jwt.NewNumericDate(now.Add(s.ttl)),
        },
    }

    token := jwt.NewWithClaims(
        jwt.SigningMethodHS256,
        claims,
    )

    signedToken, err := token.SignedString(s.secret)
    if err != nil {
        return "", errors.New("sign access token")
    }

    return signedToken, nil
}

func (s *TokenService) Parse(rawToken string) (*Claims, error) {
    claims := new(Claims)

    token, err := jwt.ParseWithClaims(
        rawToken,
        claims,
        func(token *jwt.Token) (any, error) {
            if token.Method != jwt.SigningMethodHS256 {
                return nil, errors.New("unexpected signing method")
            }

            return s.secret, nil
        },
        jwt.WithIssuer(s.issuer),
        jwt.WithExpirationRequired(),
    )

    if err != nil ||
        token == nil ||
        !token.Valid ||
        claims.CustomerID == 0 {
        return nil, errors.New("invalid or expired token")
    }

    return claims, nil
}
