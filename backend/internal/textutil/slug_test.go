package textutil

import "testing"

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Giả tưởng":                 "gia-tuong",
		"Đắc Nhân Tâm":              "dac-nhan-tam",
		"Harry Potter (#1) & Co.":   "harry-potter-1-co",
		"  --Khoa học viễn tưởng--": "khoa-hoc-vien-tuong",
		"":                          "",
	}
	for in, want := range cases {
		if got := Slugify(in); got != want {
			t.Errorf("Slugify(%q) = %q, muốn %q", in, got, want)
		}
	}
}

func TestRemoveDiacritics(t *testing.T) {
	if got := RemoveDiacritics("Nguyễn Thị Đào"); got != "Nguyen Thi Dao" {
		t.Errorf("RemoveDiacritics sai: %q", got)
	}
}
