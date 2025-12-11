package middleware

import (
    "net/http"
    "strings"

    "github.com/gin-gonic/gin"
    "github.com/golang-jwt/jwt/v5"
    "os"
)

type Claims struct {
    ID         uint   `json:"id"`
    Email      string `json:"email"`
    Permission string `json:"permission"`
    jwt.RegisteredClaims
}

func AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        authHeader := c.GetHeader("Authorization")
        if authHeader == "" {
            c.JSON(http.StatusUnauthorized, gin.H{
                "error": "Token não fornecido",
            })
            c.Abort()
            return
        }

        tokenString := strings.TrimPrefix(authHeader, "Bearer ")
        claims := &Claims{}

        token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
            return []byte(os.Getenv("JWT_SECRET")), nil
        })

        if err != nil || !token.Valid {
            c.JSON(http.StatusUnauthorized, gin.H{
                "error": "Token inválido",
            })
            c.Abort()
            return
        }

        // Armazena claims no contexto
        c.Set("user_id", claims.ID)
        c.Set("permission", claims.Permission)
        c.Next()
    }
}

// Middleware para verificar permissão específica
func RequirePermission(requiredPermission string) gin.HandlerFunc {
    return func(c *gin.Context) {
        permission, exists := c.Get("permission")
        if !exists || permission.(string) != requiredPermission {
            c.JSON(http.StatusForbidden, gin.H{
                "error": "Permissão insuficiente",
            })
            c.Abort()
            return
        }
        c.Next()
    }
}