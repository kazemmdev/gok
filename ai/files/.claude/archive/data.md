# Data

Rules and meaning the schema cannot express: who may change what, state transitions,
uniqueness across fields, what a delete does to children. The migrations are the source of
truth for fields; do not copy them here.

Label: `area:data`. One `##` section per entity group, so a task reads only its own.

{{DATA_RULES}}
