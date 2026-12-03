# Day 6 - Protocol Buffers
- Protobuf: 34 bytes vs JSON: 71 bytes for the same User.
- Wire format: tag = (field_number << 3) | wire_type, then the value.
- Field numbers go on the wire, not field names. Never reuse or change them.
- Adding a new field is safe: old data decodes, new field gets its zero value.
- Removing a field: mark its number `reserved`.
