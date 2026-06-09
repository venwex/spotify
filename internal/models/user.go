package models

import "time"

type Role string // user or admin

const (
	RoleUser  Role = "user"
	RoleAdmin Role = "admin"
)

type SubscriptionType string // free or premium

const (
	SubscriptionFree    SubscriptionType = "free"
	SubscriptionPremium SubscriptionType = "premium"
)

type User struct {
	ID               int64            `db:"id"`
	Email            string           `db:"email"`
	Username         string           `db:"username"`
	Password         string           `db:"password_hash"`
	Role             Role             `db:"role"`
	SubscriptionType SubscriptionType `db:"subscription_type"`
	CreatedAt        time.Time        `db:"created_at"`
	UpdatedAt        time.Time        `db:"updated_at"`
}

/*
Поле
Тип
Описание
id
bigint
ID пользователя
email
varchar
Email
password_hash
varchar
Хэш пароля
username
varchar
Имя пользователя
role
varchar
USER / ADMIN
subscription_type
varchar
FREE / PREMIUM
created_at
timestamp
Дата создания
updated_at
timestamp
Дата обновления


*/
