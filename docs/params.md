# Params and struct design

Rules for the public `Params` and read model structs. They apply to every
package and every new function. The goal is that consumers do not have to
learn a different interpretation of `nil`, `""`, `false` and zero values per
resource.

## Rules

| Kind | Field type | Meaning of the zero value |
|---|---|---|
| Identity / selector / required field | value | invalid, reject in validation |
| Required field whose zero value is valid | pointer | `nil` = missing, reject in validation |
| Read model, Windows cannot express "no value" | value | the actual value |
| Read model, Windows can express "no value" (JSON `null` or a sentinel) | pointer | `nil` = not set / never |
| Create property, Go zero equals the default or is invalid | value | documented default / not set |
| Create property, Go zero is a valid explicit setting that differs from the default | pointer | `nil` = cmdlet default |
| Update property, optional | pointer | `nil` = unchanged, pointer to zero = set (string `""` clears) |
| Cmdlet switch / action flag | `bool` | `false` = flag not passed |
| Slice / map | slice/map | Create: full value; Update: `nil` = unchanged, non-nil empty = clear |

### Read models

- Only use a pointer when Windows can actually return "not set" and the value
  matters to consumers. Do not add pointers "just in case".
- Windows may return a sentinel date or value instead of `null`. Verify the
  real PowerShell output on a Windows host and map both `null` and sentinels
  to `nil`. Never leak a magic value to consumers.
- Internal parsing types must preserve the difference between `null` and a
  parsed value. If a parsing type cannot do that, fix the parsing type rather
  than guessing in the converter.
- Strings stay `string` unless Windows really returns `null` for them.

### Create

- Create is a full specification of the new object.
- Default to plain values and document what the zero value means.
- Fields where the Go zero value equals the cmdlet default (or is not a valid
  value) stay plain: zero means "not passed, use the default".
- If Go's zero value is a valid explicit setting that differs from the cmdlet
  default, use a pointer so `nil` can mean "use the cmdlet default".

### Update

- Every optional property is a pointer. `nil` leaves it unchanged, a non-nil
  pointer sets the value. This includes types where the zero value is invalid.
  No exceptions: one rule for all resources.
- A pointer to the zero value is an explicit setting: `*string` to `""` clears,
  `*bool` to `false` disables, numeric pointers to `0` set zero.
- An update with no optional field set is a validation error, not a silent
  no-op. If an update has only a single required property, that field is
  required.
- Identity fields stay plain values.
- Cmdlet switches that only act when true stay plain `bool`.
- Slices/maps: `nil` leaves it unchanged, a non-nil empty value clears it.
- Secrets follow the same rule and must still be redacted from commands and
  errors.

### Delete

Plain values only. There is no "unchanged" state; action flags are plain
`bool`.
