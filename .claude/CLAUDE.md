# Related Documents
The business requirements are in @../Docs/Design-Docs/Business-Requirement.md
The architecture decisions of the bookstore eccommerce are in @../Docs/Design-Docs/Architecture-Design.md. It includes what are the microservices, interactions between microservices, system operations (requests must handle) of each microservices.
The architecture and design decisions for employee-service-bootstraper are in @../Docs/Microservice-Ecommerce-Docs/Employee-Service-Bootstrapper.md
# Brief description about the project
I want to apply microservice architecture and patterns to tackle problems arise in this architecture by building an ecommerce bookstore. For each services, I use hexagonal architecture, golang as the main language for backend, package go-chi for handling https request. Currently, I have not configure the project to operate in HTTPS yet. I will do that later, so everything is in HTTP ONLY FOR NOW.
The code for customer service is in ./../Customer-Service
The code for api gatway is in ./../API-Gateway