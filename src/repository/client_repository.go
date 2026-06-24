package repository

import (
	"gorm.io/gorm"
	"github.com/yourusername/client-api/src/model"
)

type ClientRepository struct {
	db *gorm.DB
}

func (cr *ClientRepository) CreateClient(client model.Client) (model.Client, error) {
	if err := cr.db.Create(&client).Error; err!= nil {
	return model.Client{}, err
	}
	return client, nil
}

func (cr *ClientRepository) GetClient(id string) (model.Client, error) {
	var client model.Client
	if err := cr.db.First(&client, id).Error; err!= nil {
	return model.Client{}, err
	}
	return client, nil
}

func (cr *ClientRepository) UpdateClient(client model.Client) (model.Client, error) {
	if err := cr.db.Save(&client).Error; err!= nil {
	return model.Client{}, err
	}
	return client, nil
}

func (cr *ClientRepository) DeleteClient(id string) error {
	if err := cr.db.Delete(&model.Client{}, id).Error; err!= nil {
	return err
	}
	return nil
}