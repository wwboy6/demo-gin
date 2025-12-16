package store

import (
	"demo-gin/models"
	"sync"
)

var (
	mu     sync.Mutex
	users        = make([]models.User, 0)
	nextID int64 = 1
)

func CreateUser(name, email string) models.User {
	mu.Lock()
	defer mu.Unlock()
	u := models.User{
		ID:    nextID,
		Name:  name,
		Email: email,
	}
	nextID++
	users = append(users, u)
	return u
}

func GetUser(id int64) (models.User, bool) {
	mu.Lock()
	defer mu.Unlock()
	for _, u := range users {
		if u.ID == id {
			return u, true
		}
	}
	return models.User{}, false
}

func ListUsers() []models.User {
	mu.Lock()
	defer mu.Unlock()
	out := make([]models.User, len(users))
	copy(out, users)
	return out
}
