package main

import (
	"encoding/hex"
	"fmt"
	"log"

	"github.com/godoftrad/system-design-100/day06-protobuf/user"
	"google.golang.org/protobuf/proto"
)

func main() {
	// Bytes produced by the OLD schema (before "name" existed)
	old, err := hex.DecodeString("082a121074657374406578616d706c652e636f6d1a0561646d696e1a036465762001")
	if err != nil {
		log.Fatal(err)
	}

	var u user.User
	if err := proto.Unmarshal(old, &u); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("id=%d email=%s roles=%v name=%q\n", u.GetId(), u.GetEmail(), u.GetRoles(), u.GetName())
}
