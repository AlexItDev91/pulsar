package main

const legacyPolicy = `
# Pulsar read-only SSH viewer
Match User pulsar-view
    AuthenticationMethods publickey
    AuthorizedKeysFile /etc/pulsar/authorized_keys
    ForceCommand /opt/pulsar/current/exporter
    DisableForwarding yes
    PermitTTY no
    PermitUserRC no
`

const policy = legacyPolicy + "    ExposeAuthInfo yes\n"
