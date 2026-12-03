package main

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/godoftrad/system-design-100/day06-protobuf/user"
	"google.golang.org/protobuf/proto"
)

func main() {
	u := &user.User{
		Id:     42,
		Email:  "test@example.com",
		Roles:  []string{"admin", "dev"},
		Status: user.Status_STATUS_ACTIVE,
	}

	pb, err := proto.Marshal(u)
	if err != nil {
		log.Fatal(err)
	}
	js, err := json.Marshal(u)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Protobuf: %d bytes\n%x\n\n", len(pb), pb)
	fmt.Printf("JSON:     %d bytes\n%s\n\n", len(js), js)

	var decoded user.User
	if err := proto.Unmarshal(pb, &decoded); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Decoded email:", decoded.GetEmail())
}
