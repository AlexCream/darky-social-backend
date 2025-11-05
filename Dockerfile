FROM golang:1.24-alpine
# AS builder

RUN mkdir /app
WORKDIR /app

RUN apk add --no-cache git


COPY go.mod go.sum ./

RUN go env -w GOFLAGS=-buildvcs=false

#RUN go mod download

# Build app

EXPOSE 8080

CMD ["tail", "-f", "/dev/null"]






