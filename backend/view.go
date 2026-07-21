package main

import "os"

func renderHomepage () ([]byte, error) {
	content, err := os.ReadFile("/home/nico/mis-apps/chat-app/frontend/index.html")
	if err != nil {
		return nil, err
	}

	return content, nil
}

func renderSignUp () ([]byte, error) {
	content, err := os.ReadFile("/home/nico/mis-apps/chat-app/frontend/signup.html")
	if err != nil {
		return nil, err
	}

	return content, nil
}

func renderSignIn () ([]byte, error) {
	content, err := os.ReadFile("/home/nico/mis-apps/chat-app/frontend/signin.html")
	if err != nil {
		return nil, err
	}

	return content, nil
}

func renderChatroom () ([]byte, error) {
	content, err := os.ReadFile("/home/nico/mis-apps/chat-app/frontend/prototype.html")
	if err != nil {
		return  nil, err
	}

	return content, nil
}
