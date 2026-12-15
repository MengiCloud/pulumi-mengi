# pulumi-mengi

## Keep the three Mengi Cloud clients in step

Three repositories manage Mengi Cloud through its API:

- **MengiCloud/terraform-provider-mengi**: the Terraform and OpenTofu
  provider.
- **MengiCloud/pulumi-mengi** (this one): the Pulumi provider, built from the
  Terraform provider with the Pulumi Terraform bridge.
- **MengiCloud/ansible-collection-cloud**: the `mengi.cloud` Ansible
  collection, written by hand.

A change to what one of them offers is made in all three: a new option, a
changed validation or default, a new resource or module, a removed field.
Open a pull request in each and link them to one another.

- A resource or its arguments are not changed here: change the Terraform
  provider first. Once that is merged, `make bump-tf-provider REF=<commit>`
  pins it and regenerates the schema and every SDK. Pin the merged commit
  on terraform-provider-mengi's main, not a branch commit that a squash
  merge drops.
- In ansible-collection-cloud: the module and its unit tests, and an entry
  in its CHANGELOG.md.

Each repository releases on its own.
