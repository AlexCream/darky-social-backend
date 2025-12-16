/api/auth/register
curl -k -H "Content-Type: application/json" http://127.0.0.1:50604/api/auth/register -X POST -d @data/registerData.json
curl -k -H "Content-Type: application/json" https://db-host/api/auth/register -X POST -d @data/registerData.json


/api/auth/login
curl -v -k -H "Content-Type: application/json" http://127.0.0.1:50604/api/auth/login -X POST -d @data/loginData.json
curl -v -k -H "Content-Type: application/json" https://db-host/api/auth/login -X POST -d @data/loginData.json

/api/auth/logout
curl -v -k -H "Content-Type: application/json" http://127.0.0.1:50604/api/auth/logout -X POST


/api/auth/check
curl -v -k -H "Content-Type: application/json" --cookie "session=3P0iawg6NX3CZoNs0aoiEj5iARdIr_AwQIu98yQ-MtY" https://darky.blog/api/auth/check -X GET 

/api/users/profile
curl -v -k -H "Content-Type: application/json" --cookie "session=B7RS7XCX_Q2ScEd_5aG2r2cFSEZhBVAh8MhOMCWaJpc" https://darky.blog/api/users/profile?username=sims3 -X GET





<!-- obtener perfil de usuario -->
curl -k -H "Content-Type: application/json" --cookie "session=B7RS7XCX_Q2ScEd_5aG2r2cFSEZhBVAh8MhOMCWaJpc" https://darky.blog/api/users/profile?username=sims3 -X GET

<!-- registro -->
curl -k -v -X POST https://db-host/api/auth/register -H "Content-Type: application/json" -d '{"email": "QA_TestFinal@test.com", "password": "password123", "passwordConfirm": "password123", "username": "QA_Final"}'

<!-- login -->
curl -k -v -c cookies.txt -X POST https://db-host/api/auth/login -H "Content-Type: application/json" -d '{"email": "QA_TestFinal@test.com", "password": "password123"}'

<!-- login fallido -->
curl -k -v -X POST https://db-host/api/auth/login -H "Content-Type: application/json" -d '{"email": "QA_TestFinal@test.com", "password": "asdfgerfdsve"}'

<!-- crear post -->
curl -k -v -b cookies.txt -X POST https://db-host/api/blog -H "Content-Type: application/json" -d '{"title": "Blog de Prueba QA", "description": "Este es un post creado desde la terminal para validar el backend", "content_body": "<h1>Hola Mundo</h1><p>Contenido HTML de prueba.</p>", "tags": ["QA", "Testing"]}'

<!-- obtener posts con paginacion -->
curl -k -v -b cookies.txt -X GET "https://db-host/api/blog?offset=0"

<!-- seguir a un usuario -->
curl -k -v -b cookies.txt -X POST https://db-host/api/me/follow/11 -H "Content-Type: application/json" -d '{}'

<!-- dejar de seguir a un usuario -->
curl -k -v -b cookies.txt -X DELETE https://db-host/api/me/follow/11

<!-- calificar un blog -->
curl -k -v -b cookies.txt -X POST https://db-host/api/blog/me/reaction/yax5vB0OH3LZCICghV5WWM7P -H "Content-Type: application/json" -d '{"stars": 5}'

<!-- logout -->
curl -k -v -b cookies.txt -X POST https://db-host/api/auth/logout

<!--  -->
<!-- -v para ver detalles completos -->