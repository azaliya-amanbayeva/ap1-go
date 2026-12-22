package main

import "fmt"

type Shelf struct{ 
	titles []string 
} 

func (s *Shelf) Add(t string) { 
	s.titles = append(s.titles, t) 
} 

func main() {
	sh := Shelf{} 
	sh.Add("Go") 
	fmt.Println(len(sh.titles))
}