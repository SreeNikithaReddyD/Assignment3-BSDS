from locust import FastHttpUser, task, between

class MyUser(FastHttpUser):
    # Users will wait between 0.5 and 2.5 seconds between tasks.
    wait_time = between(0.5, 2.5)

    # This GET task will be picked 3 times more often than the POST task.
    @task(3)
    def get_item(self):
        self.client.get("/items", name="/items [GET]")

    @task(1)
    def post_item(self):
        headers = {'content-type': 'application/json'}
        payload = {"name": "test_item"}
        self.client.post("/items", json=payload, headers=headers, name="/items [POST]")