# estágio 1: compila o binário
FROM golang:1.27-alpine AS build
WORKDIR /src

# baixa as dependências antes, para aproveitar o cache do docker
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /ingressos .

# estágio 2: imagem final só com o binário (o HTML/CSS/JS vai embutido nele)
FROM alpine:3.22
WORKDIR /app
COPY --from=build /ingressos /app/ingressos

EXPOSE 8443
CMD ["/app/ingressos"]
