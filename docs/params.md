# Params and struct design

Rules for the public `Params` and read model structs. They apply to every
package and every new function. The goal is that consumers do not have to
learn a different interpretation of `nil`, `""`, `false` and zero values per
resource.

## Common field semantics

- Use pointers for optional scalar fields when omission must be distinguishable
  from a valid zero value.
- Slices and maps use their native `nil` versus non-nil empty distinction.
- Distinguish boolean properties from one-way action flags. The underlying
  PowerShell parameter type does not determine the Go field type.
- Identity and selector fields stay plain values. If a method accepts both a
  name and an identifier, document and test which one takes precedence.

## Read models

- Use a value when Windows cannot express "no value".
- Use a pointer where absence is a meaningful, observable state. Document on
  the field what `nil` means.
- Preserve the difference between absent, empty, zero and sentinel values
  during JSON parsing. Fix the internal parsing type if it cannot express that
  difference.
- Do not conflate unknown, unavailable and never-set states unless their
  semantics are genuinely equivalent.
- Normalize Windows-specific `null` values and sentinels at the parsing or
  conversion boundary. Never leak a magic value to consumers.
- Strings stay `string` unless Windows can return `null` and absence matters to
  consumers. When absence is documented as equivalent to the empty value, a
  value type or `nil` slice may be used.
- Do not add pointers "just in case"; verify the real PowerShell output on a
  Windows host.

## Create

- Create describes the desired initial state, not a partial update.
- Omitted optional fields use documented **library defaults**. The library
  defines its defaults explicitly and sends them to PowerShell instead of
  relying on cmdlet defaults, so a Windows update cannot silently change the
  library behavior. A cmdlet default may be chosen as a library default, but it
  must be documented and sent explicitly.
- A cmdlet default may only be delegated to when there is no suitable explicit
  alternative, and never when the cmdlet can become interactive or otherwise
  unsuitable for remote automation.
- An explicitly set value overrides the library default.
- Default to plain values and document what the zero value means.
- Fields where the Go zero value equals the library default (or is not a valid
  value) stay plain: zero means "use the library default".
- If Go's zero value is a valid explicit setting that differs from the library
  default, use a pointer so `nil` means "use the library default".
- Boolean properties use a pointer when `false` and `true` must be
  distinguishable from the default. One-way action flags stay plain `bool`;
  `false` means no action.
- Slices/maps are the full value of the create request.

## Update

- Every optional scalar property is a pointer. `nil` leaves it unchanged, a
  non-nil pointer explicitly requests the supplied value, including its zero
  value.
- Whether a zero value means clearing, setting an empty value, or a validation
  error is field-specific. Document and validate it on the field; `""` is not
  automatically a clear operation.
- One-way action flags remain plain `bool`; only `true` triggers the action.
- Slices/maps: `nil` leaves the value unchanged, a non-nil empty value clears
  it. If the Windows operation cannot clear the collection, return an error.
- An update with no requested mutation is a validation error, not a silent
  no-op. A mutation is: any non-nil pointer (including a pointer to a zero
  value), a non-nil empty slice/map, or an action flag set to `true`. A
  `false` action flag and all unset pointers do not count.
- Validate mutually exclusive fields and return a clear validation error.
- Secrets follow the same presence semantics and must be redacted from
  commands, errors and validation errors.

## Delete

Plain values only. There is no "unchanged" state; action flags are plain
`bool`.
