package utils

import (
	"errors"
	"regexp"
	"strings"
)

var emailRe = regexp.MustCompile(`^[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}$`)

func ValidateEmail(email string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	if len(email) < 6 || len(email) > 120 || !emailRe.MatchString(email) {
		return errors.New("invalid email")
	}
	return nil
}

func ValidatePassword(p string) error {
	p = strings.TrimSpace(p)
	if len(p) < 8 || len(p) > 64 {
		return errors.New("password must be 8-64 chars")
	}
	return nil
}

func ValidateName(name string) error {
	name = strings.TrimSpace(name)
	if len(name) < 2 || len(name) > 60 {
		return errors.New("name must be 2-60 chars")
	}
	return nil
}

func ValidatePetName(name string) error {
	name = strings.TrimSpace(name)
	if len(name) < 2 || len(name) > 60 {
		return errors.New("pet name must be 2-60 chars")
	}
	return nil
}

func ValidatePetBreed(b string) error {
	b = strings.TrimSpace(b)
	if len(b) < 2 || len(b) > 60 {
		return errors.New("breed must be 2-60 chars")
	}
	return nil
}

func ValidateProductName(n string) error {
	n = strings.TrimSpace(n)
	if len(n) < 2 || len(n) > 80 {
		return errors.New("product name must be 2-80 chars")
	}
	return nil
}

func ValidateProductCategory(c string) error {
	c = strings.TrimSpace(c)
	if len(c) < 2 || len(c) > 60 {
		return errors.New("category must be 2-60 chars")
	}
	return nil
}

func PlaceholderPetImage() string {
	return "https://images.unsplash.com/photo-1548199973-03cce0bbc87b?auto=format&fit=crop&w=1200&q=70"
}

func PlaceholderProductImage() string {
	return "https://images.unsplash.com/photo-1583337130417-3346a1be7dee?auto=format&fit=crop&w=1200&q=70"
}
