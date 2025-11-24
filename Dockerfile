FROM golang:1.24-alpine

RUN mkdir /app
WORKDIR /app

RUN apk add --no-cache git

RUN echo 'DB_DSN=darky:CHANGE_ME@tcp(db-host:3306)/darky_dev?parseTime=true' > /etc/.env
#RUN echo 'MONGO_DSN=darky:CHANGE_ME@tcp(db-host:3306)/darky_dev?parseTime=true' >> /app/.env
RUN echo 'PROD=false' >> /etc/.env

COPY go.mod go.sum ./
RUN go env -w GOFLAGS=-buildvcs=false



#RUN go mod download

EXPOSE 3000

CMD ["tail", "-f", "/dev/null"]






