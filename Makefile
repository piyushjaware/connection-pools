.PHONY: run_mysql

run_mysql:
	docker run --name mysql_container \
		-e MYSQL_ROOT_PASSWORD=root \
		-e MYSQL_DATABASE=testdb \
		-p 3306:3306 \
		-d \
		mysql:latest

.PHONY: stop_mysql

stop_mysql:
	docker stop mysql_container
	docker rm mysql_container

