#!/bin/bash

set -e

NAMESPACE=${1:-default}
VERSION=${2:-latest}

echo "Deploying ip-tracker-service to namespace: ${NAMESPACE}"

# Create namespace if it doesn't exist
kubectl create namespace ${NAMESPACE} --dry-run=client -o yaml | kubectl apply -f -

# Apply configurations
echo "Applying ConfigMap..."
kubectl apply -f deployments/openshift/configmap.yaml -n ${NAMESPACE}

echo "Applying Secret..."
kubectl apply -f deployments/openshift/secret.yaml -n ${NAMESPACE}

echo "Applying Service..."
kubectl apply -f deployments/openshift/service.yaml -n ${NAMESPACE}

echo "Applying Deployment..."
kubectl apply -f deployments/openshift/deployment.yaml -n ${NAMESPACE}

echo "Applying Route..."
kubectl apply -f deployments/openshift/route.yaml -n ${NAMESPACE}

# Wait for deployment to be ready
echo "Waiting for deployment to be ready..."
kubectl rollout status deployment/ip-tracker-service -n ${NAMESPACE}

# Get the route URL
echo "Getting route URL..."
ROUTE_URL=$(kubectl get route ip-tracker-service -n ${NAMESPACE} -o jsonpath='{.spec.host}')

echo ""
echo "Deployment completed successfully!"
echo "Service URL: https://${ROUTE_URL}"
echo ""
echo "Test the service with:"
echo "curl -X POST https://${ROUTE_URL}/api/v1/data -H 'Content-Type: application/json' -d '{\"message\":\"test\"}'"