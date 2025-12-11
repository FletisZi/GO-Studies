package models

type User struct {
    ID       uint   `gorm:"primaryKey" json:"id"`
    Name     string `json:"name"`
    Email    string `gorm:"uniqueIndex" json:"email"`
    Password string `json:"-"` // Nunca retornar senha em JSON
}

// Tabela personalizada
func (User) TableName() string {
    return "users"
}