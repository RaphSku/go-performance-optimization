# Case-Study

> **NOT FOR PRODUCTION**<br>
> Educational content about performance optimizations in Go

## Description

In this case-study, we will explore how we can apply some performance optimization techniques in Go in order to improve the performance of a server. The server does only a few things, it has an "in-memory database" that allows to store messages. These messages have an `ID` and a `Content` which can be any string value. The server offers the following endpoints in order to interact with it:

- `GET /api/v1/messages`
    
    This endpoint will retrieve all messages and return them to you.
    ```bash
    PORT=<SERVER_PORT> make get-messages
    ```

- `GET /api/v1/filter/messages`

    This endpoint will filter all messages and return only those that match filter criteria. You can specify a filter in two ways over a query parameter:
    
    * Either you use `contains` and specify a string value, then you will get back all messages whose content contains the specified string as a substring.
    * Or you use `regex` and specify a regex pattern, then you will get back all messages whose content matches the regex.
    
    You cannot use both query parameters at the same time, this will throw an error.

    ```bash
    PORT=<SERVER_PORT> SEARCH=<YOUR_SEARCH_STRING> make filter-messages
    PORT=<SERVER_PORT> REGEX=<YOUR_REGEX> make filter-messages-regex
    ```

    **Note**: Since the `regex` is passed as a query parameter, you cannot directly use your regex pattern but instead it need to encode it properly, you can use the program in the `utilities` directory.

- `GET /api/v1/count/words`

    This endpoint will count the number of words used across all messages and returns the words themselves and the count.

    ```bash
    PORT=<SERVER_PORT> make count-words
    ```

- `POST /api/v1/message`

    This endpoint allows you to post a single message.

    ```bash
    PORT=<SERVER_PORT> CONTENT=<YOUR_MESSAGE> make post-message
    ```

If you are curious on how to use these endpoints, have a look at `API.mk`.

## Learning Path

### Unoptimized Server

1. Build server with

    ```bash
    OPT=false make build
    ```

    which will generate a binary for the unoptimized server and place it under `./bin`.

2. Run the server with

    ```bash
    PORT=10300 PPROF_SERVER_PORT=10301 ./bin/server
    ```

    If you don't set `PORT` or `PPROF_SERVER_PORT`, the default address will be used for each.


3. It is time to generate a CPU profile with pprof. You need to open two tabs, run this
   command in the first tab:

   ```bash
   OPT=false PPROF_SERVER_PORT=10301 PPROF_CPU_UI_PORT=10302 make create-cpu-profile
   ```

   If you additionally set `SECONDS`, you can influence how many seconds pprof should profile your server.

   In the second tab, you need to run 
   
   ```bash
   cd load-testing && PORT=10300 k6 run load_test.js
   ```

   in order to generate load on your server.

   **NOTE**: When running the first command, you need to quickly start the second since we want to generate load while pprof is sampling data.

   After pprof has finished sampling, a UI should open up or simply open `http://localhost:10302/debug/pprof/` in your browser and you should see a UI of the CPU profile.

4. (Optional) To get additional profiles:

    1. To get an allocation profile, run

        ```bash
        OPT=false PPROF_SERVER_PORT=10301 PPROF_ALLOCATIONS_UI_PORT=10303 make pprof-allocations
        ```
    
        and go to `http://localhost:10303/debug/pprof/allocs` to see the allocations UI.

    2. To get a trace, run

        ```bash
        OPT=false PPROF_SERVER_PORT=10301 PPROF_TRACE_SECONDS=5 make trace
        ```
    
        and go to `http://localhost:<PORT_DISPLAYED>/debug/pprof/trace` to see the trace UI.

### Optimized Server

You can redo the same steps as in the unoptimized case but you simply need to specify `OPT=true` instead of `OPT=false` and run the optimized binary.