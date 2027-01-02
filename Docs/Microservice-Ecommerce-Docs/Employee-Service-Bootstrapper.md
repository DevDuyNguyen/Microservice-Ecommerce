
# Manage bootstrap admin accounts
# Brief introduction
The rule of managing accounts is as follow. Only the accounts with admin role can create and manage employee accounts. However, this rule has a check-and-egg problem of who will and can create admin accounts. If that is another admin account A, then the same question applies into a deadlock.
To solve this problem, I borrowed the bootstrap admin design from OpenStack Keystone with some refinements (which can be bad due to my ignorance in this matter). The idea is as follow:
1. There will be a bootstrap binary employee-service-bootstrapper which only allows the trusted people to create and manage a bootstrap admin account.
2. After creating the bootstrap admin, we can login into the employee-service via this account to create and manage admin accounts.
3. Then, use the binary to deactivate the bootstrap admin.
# Requirements
## R1: Binary can only be accessed by trusted people
Here we will follow the most naive approach of "*the ability to access the employee-service deployment is the credential*". The employee-service and its database live an isolated private network, so only machines within that network can access the employee database to create bootstrap admin. Therefore, whoever has access to this private network is considered as the trusted people.
## R2: Only one bootstrap admin (active or inactive) at any time
## R3: Trusted people must provide account and password name for creating a bootstrap admin
## R4: Trusted people can deactivate a bootstrap admin
Deactivation without deleting is desired to recover locked admin accounts
## R5: Trusted people can reactivate a bootstrap admin
## R6: Trusted people can remove the current bootstrap admin
This is desired when the bootstrap admin is compromised and the password has been changed
## R7: The execution of the bootstrap binary must not affect the running of the employee service
# Deployment
The bootstrap binary will be executed as a one-off container in order to not affect the running containers of employee service.
# Design and Implementation Decisions
## Solution Strategy
The bootstrap binary will be a CLI program. Its architecture will follow hexagonal architecture.
## CLI interface design
### Sub-command admin
Create bootstrap admin:
```
employee-service-bootstrap admin create --username <name> --password <password>
```
Deactivate bootstrap admin:
```
employee-service-bootstrap admin deactivate --username <username>
```
Reactivate bootstrap admin:
```
employee-service-bootstrap admin reactivate --username <username>
```
Remove bootstrap admin:
```
employee-service-bootstrap admin remove --username <username>
```



