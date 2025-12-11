package services

import (
    "errors"

    "github.com/fletiszi/server/config"
    "github.com/fletiszi/server/models"
    "gorm.io/gorm"
)

type ClientService struct {
    db *gorm.DB
}

func NewClientService() *ClientService {
    return &ClientService{
        db: config.GetDB(),
    }
}

func (s *ClientService) GetAllClients(limit, offset int) ([]models.Client, error) {
    var clients []models.Client
    result := s.db.Limit(limit).Offset(offset).Find(&clients)
    return clients, result.Error
}

func (s *ClientService) GetClientByID(id uint) (*models.Client, error) {
    var client models.Client
    result := s.db.First(&client, id)
    if result.Error != nil {
        if errors.Is(result.Error, gorm.ErrRecordNotFound) {
            return nil, errors.New("cliente não encontrado")
        }
        return nil, result.Error
    }
    return &client, nil
}

func (s *ClientService) GetClientByNumber(number string) (*models.Client, error) {
    var client models.Client
    result := s.db.Where("number = ?", number).First(&client)
    if result.Error != nil {
        if errors.Is(result.Error, gorm.ErrRecordNotFound) {
            return nil, errors.New("cliente não encontrado")
        }
        return nil, result.Error
    }
    return &client, nil
}

func (s *ClientService) CreateClient(client *models.Client) error {
    if client.Name == "" || client.Number == "" {
        return errors.New("nome e número são obrigatórios")
    }
    return s.db.Create(client).Error
}

func (s *ClientService) UpdateClient(id uint, updates *models.Client) error {
    result := s.db.Where("id = ?", id).Model(&models.Client{}).Updates(updates)
    if result.RowsAffected == 0 {
        return errors.New("cliente não encontrado")
    }
    return result.Error
}

func (s *ClientService) DeleteClient(id uint) error {
    result := s.db.Delete(&models.Client{}, id)
    if result.RowsAffected == 0 {
        return errors.New("cliente não encontrado")
    }
    return result.Error
}

func (s *ClientService) SearchClients(query string) ([]models.Client, error) {
    var clients []models.Client
    result := s.db.Where("name ILIKE ? OR email ILIKE ? OR number ILIKE ?", 
        "%"+query+"%", "%"+query+"%", "%"+query+"%").Find(&clients)
    return clients, result.Error
}