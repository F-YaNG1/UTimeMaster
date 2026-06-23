wrk.method = "POST"

wrk.body = "{\"app\":\"testUTimeMaster\",\"name\":\"测试UTimeMaster\",\"cron\":\"0 * * ? * *\",\"notifyHTTPParam\":{\"url\":\"http://127.0.0.1:9001/utimemaster/callback\",\"method\":\"POST\",\"body\":\" its time on. this is a callback msg\"}}"

wrk.headers["Content-Type"] = "application/json"

function request()
        return wrk.format('POST',nil,headers,body)
end