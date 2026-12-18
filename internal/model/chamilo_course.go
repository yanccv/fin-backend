package model

type ChamiloCourse struct {
	ID            int    `db:"id" json:"id"`
	Title         string `db:"title" json:"title"`
	Code          string `db:"code" json:"code"`
	CourseLanguage string `db:"course_language" json:"course_language"`
	Visibility    int    `db:"visibility" json:"visibility"`
	Description   string `db:"description" json:"description,omitempty"`
}

type CCourseDescription struct {
	ID          int    `db:"id" json:"id"`
	CourseCode  string `db:"c_code" json:"c_code"`
	Title       string `db:"title" json:"title"`
	Content     string `db:"content" json:"content"`
	Description string `db:"description" json:"description,omitempty"`
}

type ExtraFieldValues struct {
	ID      int    `db:"id" json:"id"`
	ItemID  int    `db:"item_id" json:"item_id"`
	FieldID int    `db:"field_id" json:"field_id"`
	Value   string `db:"value" json:"value"`
}
