FROM golang:1.24 AS builder
# starts new image using the go 1.24 image
# gives this stage the name builder 
# (we have two stages building and running the program in this case)


WORKDIR /app
# sets the directory of the container to /app
# so later "COPY" go into /app (if it doesnt exist it creates it)
# used for managment



COPY go.mod go.sum ./
# copies only the dependencies first
# so if you only change the code but not dependencies
# the rebuild is faster

RUN go mod download
# installs all the go dependencies into the container from the go mod

COPY . .   
# to copy entire project files
# from . (current local project folder)
# to . (current folder inside container (/app) )

RUN go build -o forum
# compiles the entire program into binary with the name forum inside /app


# this is the second stage (Running)
FROM debian:bookworm-slim
# starts new image based on debian linux, version bookworm, slim: being the reduced version
# the go program is already compiled into binary
# so the final image only needs a minimual linux environment to run it

WORKDIR /app
# new stage so we need to re set the working directory to /app

# the "AS builder" is used here to copy compiled files from
# first stage to the second
COPY --from=builder /app/forum .
# copies the forum (compiled binary) into /app of the final stage

COPY --from=builder /app/web ./web
# copies web folder into the final image

COPY --from=builder /app/data ./data
# copies the data folder (forum.db) into the final image

EXPOSE 8080
# doesnt do anything only to document that 
# this app listens on port 8080

CMD ["./forum"]
# so when the container starts it runs the app, (compiled binary called forum)


# docker commands

# to build the image
# docker-compose up --build

# to stop the container
# docker-compose stop

# to run the container
# docker-compose start

# to delete the container
# docker-compose down