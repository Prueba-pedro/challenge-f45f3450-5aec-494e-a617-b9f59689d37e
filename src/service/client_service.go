package service

import (
	"github.com/yourusername/client-api/src/model"
	"github.com/yourusername/client-api/src/repository"
	"github.com/yourusername/client-api/src/dto"
)

type ClientService struct {
	repository repository.ClientRepository
}

func (cs *ClientService) CreateClient(clientDTO dto.CreateClientDTO) (model.Client, error) {
	client := model.Client{
		Name:        clientDTO.Name,
		Email:       clientDTO.Email,
		DateOfBirth: clientDTO.DateOfBirth,
	}
	return cs.repository.CreateClient(client)
}

func (cs *ClientService) GetClient(id string) (model.Client, error) {
	return cs.repository.GetClient(id)
}

func (cs *ClientService) UpdateClient(id string, clientDTO dto.UpdateClientDTO) (model.Client, error) {
	client, err := cs.repository.GetClient(id)
	if err!= nil {
	return model.Client{}, err
	}
	client.Name = clientDTO.Name
	client.Email = clientDTO.Email
	client.DateOfBirth = clientDTO.DateOfBirth
	return cs.repository.UpdateClient(client)
}

func (cs *ClientService) DeleteClient(id string) error {
	return cs.repository.DeleteClient(id)
}