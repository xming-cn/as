## As

A lightweight AWS role switcher written in Go. 

### Configuration

Create `~/.aws/as` and define your roles under the `[roles]` section:

```ini
[roles]
role1_alias = <ROLE1_ARN>
role2_alias = <ROLE2_ARN>
operations = arn:aws:iam::<ACCOUNT_ID>:role/<ROLE_NAME>
administrator = arn:aws:iam::<ACCOUNT_ID>:role/<ROLE_NAME>
```

### Usage

```
as              # Interactive mode
as console      # Generate AWS Console login URL
as aksk         # Display temporary credentials
as assume       # Update the "as" profile in ~/.aws/credentials
as help         # Show help
```
