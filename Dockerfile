FROM golang:latest 
RUN mkdir /filestats
ADD . /filestats/ 
WORKDIR /filestats/filestats-app 
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o app .

FROM scratch
COPY --from=0 /filestats/filestats-app/app .
COPY --from=0 /filestats/*.txt ./
ENTRYPOINT ["./app"]
CMD ["-k=keywords.txt", "-p=4", "hc_emails.txt", "disaster_tweets.txt"]