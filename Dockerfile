# starting from image base
FROM golang:1.22.2

# lebel for server
LABEL maintainer="emoduh&somafu" \
      version="01" \
      repo="https://acad.learn2earn.ng/git/emoduh/ascii-art-web" \
      project="Ascii-Art-Web"

# set working directory
WORKDIR /app

# copy all file into image
COPY . /app

# build the image and compile go code
RUN go build -o main .

# expose the port from the sealed container
EXPOSE 8000

# start sever during runtime
CMD ["./main"]