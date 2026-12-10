# fill-zebra-print

### Purpose:
The purpose of this binary is to automate the label printing for filling the rack / manifold

### The label will have the last date fill and fill by using this format:
- MM / DD / YY BY

### Requirements:
- zebra_config.json
#### format:
```
{
    "PrinterAddress": "x.x.x.x"
}
```

### Usage: 
```go run ./cmd/fill-label -by NAME```
