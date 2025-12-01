FROM golang:1.24-alpine

RUN mkdir /app
WORKDIR /app

RUN apk add --no-cache git

RUN echo 'DB_DSN=darky:CHANGE_ME@tcp(db-host:3306)/darky_dev?parseTime=true' > /etc/.env

# Actualiza esta línea con las credenciales que SÍ funcionan
RUN echo 'MONGODB_URI=mongodb://admin:CHANGE_ME@db-host:27017/?authSource=admin' >> /etc/.env

COPY go.mod go.sum ./
RUN go env -w GOFLAGS=-buildvcs=false

#RUN go mod download

EXPOSE 3000

CMD ["tail", "-f", "/dev/null"]






