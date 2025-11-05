Comandos para ejecutar


# Crear imagen
docker build -t darky-backend .

## Prender contenedor 
docker run --name darky-backend -p 50604:3000 -v ./:/app darky-backend


# Entrar al servidor
docker exec -it darky-backend /bin/sh


go build ./cmd/server
./server

# Para contenerdor y remover
docker stop darky-backend
docker rm darky-backend
