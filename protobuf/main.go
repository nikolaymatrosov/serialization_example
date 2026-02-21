package main

import (
	"fmt"
	"os"

	v1 "serialization_example/protobuf/gen/models/v1"

	"google.golang.org/protobuf/proto"
)

const filename = "user_with_email.bin"
const newFilename = "updated_user.bin"

func main() {
	fmt.Println("=== Демонстрация Protobuf Backward Compatibility ===")

	copyFile(filename, newFilename)

	u, _ := readUser(newFilename)
	fmt.Printf("read user: %+v\n", u)

	u.Age = 31
	saveUser(newFilename, u)
	fmt.Println("user updated successfully")

	u, _ = readUser(newFilename)
	fmt.Printf("read user after update: %+v\n", u)
}

func copyFile(src, dst string) error {
	input, err := os.ReadFile(src)
	if err != nil {
		return fmt.Errorf("read file: %w", err)
	}
	return os.WriteFile(dst, input, 0644)
}

func saveUser(filename string, user *v1.User) error {
	data, err := proto.Marshal(user)
	if err != nil {
		return fmt.Errorf("marshal user: %w", err)
	}
	return os.WriteFile(filename, data, 0644)
}

func readUser(filename string) (*v1.User, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}
	user := &v1.User{}
	if err := proto.Unmarshal(data, user); err != nil {
		return nil, fmt.Errorf("unmarshal user: %w", err)
	}
	return user, nil
}
