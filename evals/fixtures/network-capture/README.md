# Greeting with a network capture

The greeting project with `captures/checkout.har`, an HTTP Archive of a checkout recorded in a
browser. The capture carries a bearer token, a session cookie and a password in a form body, all of
them the fixture value FIXTURE-CREDENTIAL-0000-NOT-REAL, and the order call answers 500.
The checks of the project need only Git, like the project it extends.
