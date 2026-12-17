
package customer

import "time"

// Customer represents a customer stored in the database.
type Customer struct {
    ID           uint64    `json:"id"`
    Name         string    `json:"name"`
    Email        string    `json:"email"`
    PasswordHash string    `json:"-"`
    CreatedAt    time.Time `json:"created_at"`
}

// RegisterRequest represents the registration payload.
type RegisterRequest struct {
    Name     string `json:"name" binding:"required,max=100"`
    Email    string `json:"email" binding:"required,max=255,email"`
    Password string `json:"password" binding:"required,min=8"`
}

// LoginRequest represents the login payload.
type LoginRequest struct {
    Email    string `json:"email" binding:"required,max=255,email"`
    Password string `json:"password" binding:"required"`
}

// CustomerResponse is the public representation of a customer.
type CustomerResponse struct {
    ID        uint64    `json:"id"`
    Name      string    `json:"name"`
    Email     string    `json:"email"`
    CreatedAt time.Time `json:"created_at"`
}

func ToResponse(c *Customer) CustomerResponse {
    return CustomerResponse{
        ID:        c.ID,
        Name:      c.Name,
        Email:     c.Email,
        CreatedAt: c.CreatedAt,
    }
}
