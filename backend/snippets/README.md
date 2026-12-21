# snippets

Generates code for a prepared request (variables already resolved, auth applied).

Languages: cURL, JavaScript fetch, Node axios, Python requests, Go net/http, PHP cURL. JSON bodies are rendered as object literals where that reads better, multipart bodies as form data, and the multipart `Content-Type` is left out because every client sets its own boundary.

To add a language, write one function `func(Input) string` and register it in `generators` and `order`.
