package models
type User struct{
  ID           int    `db:"id" json:"id"`
    Username     string `db:"username" json:"username" binding:"required"`
    Email        string `db:"email" json:"email" binding:"required"`
    Password     string `db:"password" json:"password" binding:"required"`
    RefreshToken string `db:"refresh_token" json:"refresh_token"`
    CreatedAt    string `db:"created_at" json:"created_at"`
}