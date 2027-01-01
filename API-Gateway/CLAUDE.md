# Legacy code instruction
I have develop this api gateway service for a quite. So your generated code must be compatible with my old code.
For logging an error, please use my self-build logger in ./../API-Gateway/helpers/Logger
For circuit breaker pattern, currently, please use my self-build circuit breaker in ./../API-Gateway/Adapters/Out/CircuitBreaker.go. Note, use Chris Richardson's API gateway pattern of using a Circuit Breaker to invoke services.
I have not crystalize any docs to explictly define the (RESTful, gRPC, etc) API for each services. So you will have to read the code of other services to extract their API for reasoning.