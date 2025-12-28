package Task3

import (
	"bufio"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

/*
 ======================
  MODEL USER
 ======================
*/
type User struct {
	ID   int
	Name string
}


type UserManager struct {
	userStorage map[int]*User
}

// Membuat UserManager baru dengan map kosong
func NewUserManager() *UserManager {
	return &UserManager{
		userStorage: make(map[int]*User),
	}
}

func (manager *UserManager) AddUser(newUser *User) error {
	// Cek apakah ID sudah terdaftar
	if _, isRegistered := manager.userStorage[newUser.ID]; isRegistered {
		return errors.New("user dengan ID tersebut sudah terdaftar")
	}
	manager.userStorage[newUser.ID] = newUser
	return nil
}

func (manager *UserManager) GetUserByID(userID int) (*User, error) {
	user, isFound := manager.userStorage[userID]
	if !isFound {
		return nil, errors.New("user tidak ditemukan")
	}
	return user, nil
}

// input helper
// string
func inputString(reader *bufio.Reader, message string) string {
	fmt.Print(message)
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}

// integer
func inputInteger(reader *bufio.Reader, message string) (int, error) {
	inputText := inputString(reader, message)

	number, err := strconv.Atoi(inputText)
	if err != nil {
		return 0, errors.New("input harus berupa angka")
	}

	return number, nil
}
