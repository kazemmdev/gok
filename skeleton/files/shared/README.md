# shared

Code more than one module uses: middleware (`gok make:middleware`), value
objects, small helpers. Keep business rules in the module that owns them;
move something here only when a second module needs it.
