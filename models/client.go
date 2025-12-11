package models

import (
    "time"
)

type Client struct {
    ID             uint       `gorm:"primaryKey" json:"id"`
    Name           string     `json:"name"`
    Number         string     `gorm:"uniqueIndex" json:"number"`
    Password       string     `json:"-"` // Nunca retornar em JSON
    Status         bool       `json:"status"`
    Permission     string     `json:"permission"`
    AlturaCm       string   `json:"altura_cm"`
    Email          *string    `json:"email"`
    DataNascimento *time.Time `json:"data_nascimento"`
    IDPlano        *uint      `json:"id_plano"`
    DataMatricula  *time.Time `json:"data_matricula"`
    CreatedAt      time.Time  `json:"created_at"`
    UpdatedAt      time.Time  `json:"updated_at"`
}

func (Client) TableName() string {
    return "clients"
}