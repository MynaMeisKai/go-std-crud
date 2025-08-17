package models

type User struct {
	ID       string `bson:"id,omitempty" json:"id,omitempty"`
	Name     string `bson:"name,omitempty" json:"name,omitempty"`
	Age      int    `bson:"age,omitempty" json:"age,omitempty"`
	Email    string `bson:"email,omitempty" json:"email,omitempty"`
	Password string `bson:"password,omitempty" json:"password,omitempty"`
	Roles    string `bson:"roles,omitempty"`
}
