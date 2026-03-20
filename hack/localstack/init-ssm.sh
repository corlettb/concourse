#!/bin/sh
set -eu

# Seed SSM params for demo pipelines in the main team.
TEAM_NAME="main"

seed_pipeline() {
  pipeline_name="$1"
  prefix="$2"
  count="$3"

  echo "Seeding LocalStack SSM parameters for ${TEAM_NAME}/${pipeline_name} (${count})..."

  for i in $(seq -w 1 "$count"); do
    name="/concourse/${TEAM_NAME}/${pipeline_name}/${prefix}${i}"
    value="${pipeline_name}-${prefix}${i}-value"

    aws ssm put-parameter \
      --endpoint-url "$AWS_ENDPOINT_URL" \
      --name "$name" \
      --type String \
      --overwrite \
      --value "$value" >/dev/null
  done
}

seed_pipeline "ssm-prefetch-localstack" "param" "60"
seed_pipeline "ssm-prefetch-localstack" "check-param" "40"

echo "Seed complete."
