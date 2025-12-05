FROM golang:1.22-alpine3.19 AS debug
WORKDIR /app
COPY . .
RUN go install github.com/cosmtrek/air@v1.42.0
RUN go mod download
EXPOSE 8080

CMD ["air", "-c", ".air.toml"]

#FROM golang:1.21.0-alpine AS build
#RUN apt-get update && apt-get install -y ca-certificates && update-ca-certificates
#WORKDIR /peanut
#ENV CGO_ENABLED=0
#ENV GIN_MODE=release
#ENV API_ENV=production
#COPY go.mod ./
#COPY go.sum ./
#RUN go mod download
#COPY . ./
#RUN GOOS=linux go build -tags timetzdata -mod=readonly -v -o iam
#CMD ["./server/peanut"]