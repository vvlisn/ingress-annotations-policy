#!/usr/bin/env bats

@test "reject when ingress has a denied annotation" {
  run kwctl run annotated-policy.wasm -r test_data/ingress.json --settings-json '{"denied_annotations": ["nginx.ingress.kubernetes.io/affinity"]}'

  # this prints the output when one the checks below fails
  echo "output = ${output}"

  # request rejected
  [ "$status" -eq 0 ]
  [ $(expr "$output" : '.*allowed.*false') -ne 0 ]
  [ $(expr "$output" : '.*The following annotations are not allowed.*nginx.ingress.kubernetes.io/affinity.*') -ne 0 ]
}

@test "reject when ingress has multiple denied annotations" {
  run kwctl run annotated-policy.wasm -r test_data/ingress.json --settings-json '{"denied_annotations": ["nginx.ingress.kubernetes.io/affinity", "nginx.ingress.kubernetes.io/rewrite-target"]}'

  # this prints the output when one the checks below fails
  echo "output = ${output}"

  # request rejected
  [ "$status" -eq 0 ]
  [ $(expr "$output" : '.*allowed.*false') -ne 0 ]
  [ $(expr "$output" : '.*The following annotations are not allowed.*') -ne 0 ]
}

@test "accept when ingress has no denied annotations" {
  run kwctl run annotated-policy.wasm -r test_data/ingress.json --settings-json '{"denied_annotations": ["nginx.ingress.kubernetes.io/bad-annotation"]}'

  # this prints the output when one the checks below fails
  echo "output = ${output}"

  # request accepted
  [ "$status" -eq 0 ]
  [ $(expr "$output" : '.*allowed.*true') -ne 0 ]
}

@test "accept with empty denied_annotations list" {
  run kwctl run annotated-policy.wasm -r test_data/ingress.json --settings-json '{"denied_annotations": []}'

  # this prints the output when one the checks below fails
  echo "output = ${output}"

  # request accepted
  [ "$status" -eq 0 ]
  [ $(expr "$output" : '.*allowed.*true') -ne 0 ]
}

@test "accept with empty settings" {
  run kwctl run annotated-policy.wasm -r test_data/ingress.json --settings-json '{}'

  # this prints the output when one the checks below fails
  echo "output = ${output}"

  # request accepted
  [ "$status" -eq 0 ]
  [ $(expr "$output" : '.*allowed.*true') -ne 0 ]
}
