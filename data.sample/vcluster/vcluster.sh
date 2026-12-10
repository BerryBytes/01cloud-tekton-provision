#!/bin/bash
set -e
# NAME=cloud1234
# SUBSCRIPTION_ID=c3d70ead-8311-4823-b37c-f7e12642136f
# REGION=us-east-1

# Function to upload cluster kubeconfig to 01Cloud Cluster
upload_kubeconfig() {
  echo "$UPDATE_KUBECONFIG_ENDPOINT"
  local response=$(curl -s -o /dev/null -w "%{http_code}" \
    "$UPDATE_KUBECONFIG_ENDPOINT" \
    -X PUT \
    -H "Authorization: basic $CLOUD_TOKEN" \
    -H 'Content-Type: multipart/form-data' \
    -F "file=@/workspace/kubeconfig.yaml;filename=kubeconfig.yaml"
  )
  http_status="${response: -3}"
  json_response="${response:0:${#response}-3}"

  echo "HTTP Status Code: $http_status"
  echo "Response: $json_response"

  if [ "$http_status" -eq 200 ]; then
    echo "File uploaded successfully."
    exit 0
  else
    echo "Failed to upload file. HTTP Status Code: $response"
  fi
}

# Function to generate cluster kubeconfig
generate_kubeconfig() {
  echo "!! Initializing kubeconfig process ..."
  VCLUSTER_API_URL="https://zerone-4409-9534.01cloud.com/v1"
  local GET_CLUSTER_CONFIG_ENDPOINT="$VCLUSTER_API_URL/clusters/generate-config"
  echo "Vcluster $GET_CLUSTER_CONFIG_ENDPOINT"
  local clusterId=$1
  local data='{"expiryTime":"10000h","clusterId":"'$clusterId'"}'
  local response=$(curl -X POST -s -w "%{http_code}" -s "$GET_CLUSTER_CONFIG_ENDPOINT" \
    -H "Authorization: Bearer $BEARER_TOKEN" \
    -H 'Content-Type: application/json' \
    --data-raw "$data")

  http_status="${response: -3}"
  json_response="${response:0:${#response}-3}"

  echo "Request data: $data"
  echo "HTTP Status Code: $http_status"
  echo "Response: $json_response"
  echo "$json_response" > /workspace/kubeconfig.yaml

  if [ "$http_status" -eq 200 ]; then
    echo "-----------------------------------------------------------------------------------------"
    echo "! Successfully generated kubeconfig. Thank you !! Get Config and Enjoy using Cluster !!!"
    echo "-----------------------------------------------------------------------------------------"
    upload_kubeconfig 1058
  else
    echo "Error: Unable to generate kubeconfig. HTTP Status Code: $http_status"
    echo "$response" > /workspace/kubeconfig_error.txt
    cat /workspace/kubeconfig_error.txt
  fi
}


# Function to check cluster status
check_cluster_status() {
  local cluster_id=$1
  local start_time=$(date +%s)
  local max_duration=300
  local initial_retry_interval=10
  local max_retry_interval=10
  local CLUSTER_STATUS_ENDPOINT="$VCLUSTER_API_URL/clusters/${cluster_id}/status"
  echo "Vcluster $CLUSTER_STATUS_ENDPOINT"
  retry_interval=$initial_retry_interval

  while :; do
    response=$(curl -X GET -s -w "%{http_code}" "$CLUSTER_STATUS_ENDPOINT" \
      -H "authorization: Bearer $BEARER_TOKEN")

    http_status="${response: -3}"
    json_response="${response:0:${#response}-3}"

    if [ "$http_status" -eq 200 ]; then
      status=$(echo "$json_response" | jq -r '.status')

      if [ "$status" = "Running" ]; then
        echo "status :: $status"
        echo "-----------------------------------------------------------------------------------------"
        echo "! Successfully provisionied cluster."
        echo "-----------------------------------------------------------------------------------------"
        sleep 60
        echo "ID :: $cluster_id"
        generate_kubeconfig "$cluster_id"
        return
      else
        current_time=$(date +%s)
        elapsed_time=$((current_time - start_time))

        if [ $elapsed_time -ge $max_duration ]; then
          echo "Maximum duration reached. Cluster did not reach running status within $max_duration seconds."
          exit 1
        else
          echo "Cluster status is still $status. Retrying in $retry_interval seconds..."
          sleep $retry_interval

          # Increment the retry interval, up to a maximum value
          retry_interval=$((retry_interval + 10))
          [ $retry_interval -gt $max_retry_interval ] && retry_interval=$max_retry_interval
        fi
      fi
    else
      echo "Error: HTTP Status Code is $http_status. Unable to check status."
      exit 1
    fi
  done
}

CREATE_CLUSTER_ENDPOINT="$VCLUSTER_API_URL/clusters"
echo "$CREATE_CLUSTER_ENDPOINT"
response=$(curl -X POST -s -w "%{http_code}" "$CREATE_CLUSTER_ENDPOINT" \
  -H "authorization: Bearer $BEARER_TOKEN" \
  -H 'content-type: application/json' \
  --data-raw '{"name":"'$NAME'","subscription_id":"'$SUBSCRIPTION_ID'","region":"'$REGION'"}')

# Extract the last 3 characters as they represent the HTTP status code
http_status="${response: -3}"

 # Remove the last 3 characters
json_response="${response:0:${#response}-3}"

if [ "$http_status" -eq 201 ]; then
    name=$(echo "$json_response" | jq -r '.name')
    echo "! Initializing $name provisioning cluster ..."
    cluster_id=$(echo "$json_response" | jq -r '.id')
    check_cluster_status "$cluster_id"
    exit 1   
else
    echo "Error: HTTP Status Code is $http_status $response.detail"
    exit 1
fi
