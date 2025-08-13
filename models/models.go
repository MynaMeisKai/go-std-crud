package models

type Student struct {
	ID       string `bson:"id,omitempty"`
	Name     string `bson:"name,omitempty"`
	Age      int    `bson:"age,omitempty"`
	Email    string `bson:"email,omitempty"`
	Password string `bson:"password,omitempty"`
}
