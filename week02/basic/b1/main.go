package main 
import "fmt"

type Member struct {
	ID int
	Name string
	Email string
}

func main() {
	member1 := Member{
		ID: 1,
		Name: "John",
		Email: "john@email.com",
	}
	var member2 Member
	member2.ID = 2
	member2.Name = "Steve"
	member2.Email = "steve@email.com"

	fmt.Printf("%+v\n", member1)
	fmt.Printf("%+v\n", member2)
}