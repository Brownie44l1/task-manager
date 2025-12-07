import { request as _request } from 'http';

// Simple request helper
async function req(method, path, body = null) {
  return new Promise((resolve) => {
    const options = {
      method,
      hostname: 'localhost',
      port: 8080,
      path,
      headers: { 'Content-Type': 'application/json' }
    };

    const request = _request(options, (res) => {
      let data = '';
      res.on('data', chunk => data += chunk);
      res.on('end', () => {
        try {
          resolve({ status: res.statusCode, body: JSON.parse(data) });
        } catch {
          resolve({ status: res.statusCode, body: data });
        }
      });
    });

    request.on('error', () => resolve({ status: 'ERROR', body: null }));
    if (body) request.write(JSON.stringify(body));
    request.end();
  });
}

// Test runner
async function runTests() {
  console.log('🚀 Testing all endpoints...\n');
  
  let taskId;
  let passed = 0;
  let failed = 0;

  // Helper to check result
  const check = (name, result, expectedStatus) => {
    const icon = result.status === expectedStatus ? '✅' : '❌';
    const statusMatch = result.status === expectedStatus;
    
    console.log(`${icon} ${name}`);
    console.log(`   Status: ${result.status} ${statusMatch ? '(expected)' : `(expected ${expectedStatus})`}`);
    
    if (result.body) {
      const bodyStr = JSON.stringify(result.body);
      const preview = bodyStr.length > 80 ? bodyStr.substring(0, 80) + '...' : bodyStr;
      console.log(`   Body: ${preview}`);
    }
    console.log();

    if (statusMatch) passed++;
    else failed++;
    
    return result;
  };

  // 1. CREATE - Happy path
  let result = await req('POST', '/tasks', {
    title: 'Test Task',
    description: 'Test description',
    status: 'pending'
  });
  result = check('POST /tasks (Create)', result, 201);
  taskId = result.body.id;

  // 2. GET ALL - Happy path
  result = await req('GET', '/tasks?limit=10&offset=0');
  check('GET /tasks (Get all)', result, 200);

  // 3. GET BY ID - Happy path
  result = await req('GET', `/tasks/${taskId}`);
  check(`GET /tasks/${taskId} (Get by ID)`, result, 200);

  // 4. UPDATE - Happy path
  result = await req('PUT', `/tasks/${taskId}`, {
    title: 'Updated Task',
    description: 'Updated description',
    status: 'completed'
  });
  check(`PUT /tasks/${taskId} (Update)`, result, 200);

  // 5. DELETE - Happy path
  result = await req('DELETE', `/tasks/${taskId}`);
  check(`DELETE /tasks/${taskId} (Delete)`, result, 204);

  console.log('─'.repeat(50));
  console.log('🧪 EDGE CASES\n');

  // 6. Create without title (should fail)
  result = await req('POST', '/tasks', {
    description: 'No title',
    status: 'pending'
  });
  check('POST /tasks (No title)', result, 400);

  // 7. Create without description (should fail)
  result = await req('POST', '/tasks', {
    title: 'No description',
    status: 'pending'
  });
  check('POST /tasks (No description)', result, 400);

  // 8. Get non-existent task
  result = await req('GET', '/tasks/99999');
  check('GET /tasks/99999 (Not found)', result, 404);

  // 9. Update non-existent task
  result = await req('PUT', '/tasks/99999', {
    title: 'Updated',
    description: 'Updated',
    status: 'completed'
  });
  check('PUT /tasks/99999 (Not found)', result, 404);

  // 10. Delete non-existent task
  result = await req('DELETE', '/tasks/99999');
  check('DELETE /tasks/99999 (Not found)', result, 404);

  // 11. Invalid method
  result = await req('PATCH', '/tasks');
  check('PATCH /tasks (Invalid method)', result, 400);

  // Summary
  console.log('═'.repeat(50));
  console.log(`📊 RESULTS: ${passed} passed, ${failed} failed`);
  if (failed === 0) {
    console.log('🎉 All tests passed!');
  } else {
    console.log('⚠️  Some tests failed. Check the output above.');
  }
  console.log('═'.repeat(50));
}

runTests().catch(console.error);