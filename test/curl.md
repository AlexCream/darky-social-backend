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
curl -v -k -H "Content-Type: application/json" --cookie "session=3P0iawg6NX3CZoNs0aoiEj5iARdIr_AwQIu98yQ-MtY" https://darky.blog/api/users/profile?name=foxow -X GET 

