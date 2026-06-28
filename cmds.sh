#!/bin/bash

# stop the current running docker
docker stop ascii-web-con

# remove unused object
docker system prune -f

# remove image
docker rmi -f ascii-web

# build a fresh image 
docker build -f Dockerfile -t ascii-art-web-img .

# run the image
docker run -d -p 8000:8000 --name ascii-art-web-con ascii-art-web-img

# execute 
docker exec -it ascii-art-web-con /bin/bash