package model

import "time"

type ChamiloSession struct {
	ID                     int        `db:"id" json:"id"`
	IDCoach                int        `db:"id_coach" json:"id_coach"`
	SessionCategoryID      int        `db:"session_category_id" json:"session_category_id"`
	Name                   string     `db:"name" json:"name"`
	Description            string     `db:"description" json:"description"`
	Visibility             int        `db:"visibility" json:"visibility"`
	DisplayStartDate       *time.Time `db:"display_start_date" json:"display_start_date"`
	DisplayEndDate         *time.Time `db:"display_end_date" json:"display_end_date"`
	AccessStartDate        *time.Time `db:"access_start_date" json:"access_start_date"`
	AccessEndDate          *time.Time `db:"access_end_date" json:"access_end_date"`
	NbrCourses             int        `db:"nbr_courses" json:"nbr_courses"`
	SendSubscriptionNotify int        `db:"send_subscription_notification" json:"send_subscription_notification"`
	Costo                  float64    `db:"costo" json:"costo"`
	Image                  string     `db:"image" json:"image"`
}

type PublishedSession struct {
	Session  ChamiloSession `json:"session"`
	Category interface{}    `json:"category,omitempty"`
	User     interface{}    `json:"user,omitempty"`
	URL      interface{}    `json:"url,omitempty"`
	Courses  []CourseInfo   `json:"courses,omitempty"`
}

type CourseInfo struct {
	ID          int     `json:"id"`
	Title       string  `json:"title"`
	Code        string  `json:"code"`
	Description string  `json:"description,omitempty"`
	Costo       float64 `json:"costo"`
	Moneda      string  `json:"moneda"`
	Image       string  `json:"image,omitempty"`
}
