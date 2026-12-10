"""Exercise both running APIs against PostgreSQL and Kafka."""
import concurrent.futures
import json
import subprocess
import time
import urllib.error
import urllib.request


def request(port, path, status=200, payload=None):
    data = None if payload is None else json.dumps(payload).encode()
    req = urllib.request.Request(
        f"http://localhost:{port}{path}", data=data,
        headers={"Content-Type": "application/json"},
    )
    try:
        with urllib.request.urlopen(req, timeout=15) as response:
            assert response.status == status
            return json.load(response)
    except urllib.error.HTTPError as error:
        assert error.code == status, (path, error.code, error.read())


def command(*args, input_text=None):
    return subprocess.run(
        ["docker", "compose", "exec", "-T", *args],
        input=input_text, text=True, capture_output=True, check=True,
        timeout=30,
    ).stdout.strip()


def eventually(check):
    for _ in range(120):
        try:
            if check():
                return
        except (ConnectionError, urllib.error.URLError):
            pass
        time.sleep(0.5)
    raise AssertionError("Timed out waiting for expected state")


def stock(item_id):
    return next(item["qty"] for item in request(8081, "/items") if item["id"] == item_id)


def main():
    eventually(lambda: isinstance(request(8081, "/items"), list))
    eventually(lambda: isinstance(request(8080, "/orders"), (list, type(None))))
    item_id = int(command(
        "postgres", "psql", "-U", "app", "-d", "inventory", "-Atq", "-c",
        "INSERT INTO items (name, qty, price) VALUES ('Smoke test', 8, 125) RETURNING id",
    ))
    base = {"user_id": 1, "item_id": item_id, "qty": 1}
    request(8080, "/orders", status=400, payload={})
    request(8080, "/orders/no-id", status=400)
    request(8080, "/orders/9223372036854775807", status=404)
    request(8080, "/orders", status=409, payload={**base, "qty": 9})

    with concurrent.futures.ThreadPoolExecutor(max_workers=8) as executor:
        orders = list(executor.map(lambda _: request(8080, "/orders", 201, base), range(8)))
    assert len({order["id"] for order in orders}) == 8
    for order in orders:
        assert order["total"] == 125
        assert request(8080, f"/orders/{order['id']}") == order
    assert {order["id"] for order in orders} <= {
        order["id"] for order in request(8080, "/orders")
    }
    eventually(lambda: stock(item_id) == 0)
    request(8080, "/orders", status=409, payload=base)

    # Replenish before replay so a duplicate decrement would be observable.
    command("postgres", "psql", "-U", "app", "-d", "inventory", "-c",
            f"UPDATE items SET qty=2 WHERE id={item_id}")
    order_id = orders[0]["id"]
    marker_id = -order_id + 9223372036854775807
    events = [
        {"order_id": order_id, "item_id": item_id, "qty": 1},
        {"order_id": marker_id, "item_id": item_id, "qty": 1},
    ]
    command("kafka", "/opt/kafka/bin/kafka-console-producer.sh",
            "--bootstrap-server", "localhost:9092", "--topic", "order.created",
            input_text="\n".join(map(json.dumps, events)) + "\n")
    eventually(lambda: command(
        "postgres", "psql", "-U", "app", "-d", "inventory", "-Atq", "-c",
        f"SELECT order_id FROM processed_orders WHERE order_id={marker_id}",
    ) == str(marker_id))
    assert stock(item_id) == 1
    print("Smoke OK: concurrent orders, stock depletion, HTTP validation and Kafka replay")


if __name__ == "__main__":
    main()
