#!/bin/bash

# stop the current running docker
docker stop ascii-art-web-con

# remove unused object
docker system prune -f

# remove image
docker rmi ascii-art-web-img

# build a fresh image 
docker build -t Dockerfile -t ascii-art-web-img

# run the image
docker run -t -d -p 8080:8080 --name ascii-art-web-con

# execute 
docker exec -it ascii-art-web-con /bin/bash