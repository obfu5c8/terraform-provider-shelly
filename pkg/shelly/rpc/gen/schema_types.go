package main

type Domain struct {
	Name    string
	Comment string
	Methods []Method
}

type Method struct {
	Name     string
	Comment  string
	NoParams bool
}
