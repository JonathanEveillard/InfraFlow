# Testing modules & components

## Proxmox Client

### Available Tests
- TestNewRequiresFields
- TestNewDefaultTimeout
- TestNewBadCACert
- TestDoGetSendsQueryParams
- TestDoPostSendsFormBody
- TestDoValidationError
- TestDoPermissionDenied
- TestErrorHelpersFromMessage
- TestHelpersIgnoreOtherErrors
- TestFlexInt
- TestFlexIntInvalid
- TestFlexBool
- TestFlexBoolInvalid
- TestVersion

### Running all tests
```
go test -v ./src/internal/proxmox
```

### Running individual test
```
go test -v -run '^TestVersion$' ./src/internal/proxmox
```

### Checking coverage
```
go test -cover ./src/internal/proxmox
```