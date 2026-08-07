package models

import (
	"backend/utils"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Contact struct {
	ID    primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name  string             `bson:"name" json:"name"`
	Email string             `bson:"email" json:"email"`
	Phone string             `bson:"phone" json:"phone"`
}

func (c *Contact) Encrypt() error {
	var err error

	c.Name, err = utils.Encrypt(c.Name)
	if err != nil {
		return err
	}

	c.Email, err = utils.Encrypt(c.Email)
	if err != nil {
		return err
	}

	c.Phone, err = utils.Encrypt(c.Phone)
	if err != nil {
		return err
	}

	return nil
}

func (c *Contact) Decrypt() error {
	var err error

	c.Name, err = utils.Decrypt(c.Name)
	if err != nil {
		return err
	}

	c.Email, err = utils.Decrypt(c.Email)
	if err != nil {
		return err
	}

	c.Phone, err = utils.Decrypt(c.Phone)
	if err != nil {
		return err
	}

	return nil
}
