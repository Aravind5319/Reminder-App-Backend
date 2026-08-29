# Personal Command Center API

This is a Go backend function designed to run on Appwrite Functions. It acts as an API layer between your Expo React Native application and the Appwrite database.

## 1. Creating the Appwrite Function
1. Go to your Appwrite Console.
2. Navigate to **Functions** -> **Create Function**.
3. Name it `personal-command-center-api`.

## 2. Go Runtime
Select the latest Go runtime available (e.g., **Go 1.21** or **Go 1.22** depending on your Appwrite version).

## 3. Required Environment Variables
You must set the following variables in the Appwrite Console for this function:
- `APPWRITE_ENDPOINT`: Your Appwrite endpoint (e.g., `https://cloud.appwrite.io/v1`).
- `APPWRITE_PROJECT_ID`: Your Appwrite project ID.
- `APPWRITE_API_KEY`: An API key created specifically for this backend.
- `APPWRITE_DATABASE_ID`: The ID of your Appwrite database.

**Collection IDs:**
- `APPWRITE_COLLECTION_CATEGORIES`
- `APPWRITE_COLLECTION_TASKS`
- `APPWRITE_COLLECTION_REMINDERS`
- `APPWRITE_COLLECTION_PROJECTS`
- `APPWRITE_COLLECTION_PROJECT_LOGS`
- `APPWRITE_COLLECTION_RECORDS`
- `APPWRITE_COLLECTION_RECORD_ENTRIES`
- `APPWRITE_COLLECTION_PLANS`
- `APPWRITE_COLLECTION_ACTIVITY_LOGS`

> See `.env.example` for reference.

## 4. Required API Key Permissions
The `APPWRITE_API_KEY` needs the following scopes to function properly:
- `documents.read`
- `documents.write`

*(Do NOT expose this key to your Expo frontend. Keep it only in the Function's Settings).*

## 5. How to Deploy
You can deploy using the Appwrite CLI:
```bash
appwrite functions createDeployment \
    --functionId [YOUR_FUNCTION_ID] \
    --activate true \
    --entrypoint="cmd/main.go" \
    --code="."
```
Alternatively, you can connect this GitHub repository to Appwrite and it will automatically deploy on push.

## 6. How to Test
You can test the function directly from the Appwrite Console or using `cURL`:
```bash
curl -X POST https://cloud.appwrite.io/v1/functions/[YOUR_FUNCTION_ID]/executions \
    -H "Content-Type: application/json" \
    -H "X-Appwrite-Project: [YOUR_PROJECT_ID]" \
    -d '{"action": "ping", "payload": {}}'
```

## 7. How Expo Invokes the Function
The Expo frontend uses the Appwrite Client SDK (which is safe) to invoke this function.

```javascript
import { Client, Functions } from "appwrite";

const client = new Client()
    .setEndpoint('https://cloud.appwrite.io/v1')
    .setProject('[YOUR_PROJECT_ID]');

const functions = new Functions(client);

// Example invocation
const execution = await functions.createExecution(
    '[YOUR_FUNCTION_ID]',
    JSON.stringify({
        action: 'tasks.list',
        payload: { categoryId: 'college' }
    })
);

const response = JSON.parse(execution.responseBody);
console.log(response);
```
