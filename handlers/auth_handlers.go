package handlers

import (
    "net/http"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/golang-jwt/jwt/v5"
    "github.com/fletiszi/server/middleware"
    "github.com/fletiszi/server/services"
    "os"
)

type LoginRequest struct {
    Number   string `json:"number" binding:"required"`
    Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
    Token string `json:"token"`
}

func Login(c *gin.Context) {
    var req LoginRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": err.Error(),
        })
        return
    }

    svc := services.NewClientService()  // ✅ Cria aqui
    client, err := svc.GetClientByNumber(req.Number)
 
    if err != nil || client.Password != req.Password {
        c.JSON(http.StatusUnauthorized, gin.H{
            "error": "Número ou senha inválidos",
        })
        return
    }

    // Gera token JWT
    claims := &middleware.Claims{
        ID:         client.ID,
        Email:      *client.Email,
        Permission: client.Permission,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
        },
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    tokenString, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "Erro ao gerar token",
        })
        return
    }

    c.JSON(http.StatusOK, LoginResponse{
        Token: tokenString,
    })
}