import asyncio
import json
import logging
import os
import uuid
from typing import Dict, Optional

import nats

logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s [%(levelname)s] %(message)s",
    handlers=[
        logging.StreamHandler(),
        logging.FileHandler("orchestrator.log"),
    ],
)
logger = logging.getLogger(__name__)

MAX_RETRIES = 3
RETRY_DELAY = 2


class Orchestrator:
    def __init__(self):
        self.nc: Optional[nats.NATS] = None
        self.pending: Dict[str, asyncio.Future] = {}
        self.tasks_sent = 0
        self.tasks_completed = 0

    async def connect(self):
        nats_url = os.getenv("NATS_URL", "nats://localhost:4222")
        self.nc = await nats.connect(nats_url)
        await self.nc.subscribe("tasks.completed", cb=self._on_result)
        logger.info("orchestrator connected to NATS at %s", nats_url)
        asyncio.create_task(self._log_metrics())

    async def _log_metrics(self):
        while True:
            await asyncio.sleep(30)
            logger.info(
                "metrics: tasks_sent=%d tasks_completed=%d pending=%d",
                self.tasks_sent,
                self.tasks_completed,
                len(self.pending),
            )

    async def _on_result(self, msg):
        result = json.loads(msg.data.decode())
        task_id = result.get("task_id")
        if task_id in self.pending:
            self.pending[task_id].set_result(result)
            del self.pending[task_id]
            self.tasks_completed += 1
            logger.info("task %s completed", task_id)

    async def send_task(self, task_type: str, payload: dict, timeout: int = 30) -> dict:
        task_id = str(uuid.uuid4())
        task = {
            "id": task_id,
            "type": task_type,
            **payload,
        }

        future = asyncio.get_running_loop().create_future()
        self.pending[task_id] = future
        self.tasks_sent += 1

        topic = f"tasks.{task_type}"
        await self.nc.publish(topic, json.dumps(task).encode())
        logger.info("task %s sent to %s", task_id, topic)

        try:
            result = await asyncio.wait_for(future, timeout)
            return result
        except asyncio.TimeoutError:
            del self.pending[task_id]
            logger.error("task %s timed out after %ds", task_id, timeout)
            raise TimeoutError(f"task {task_id} timed out after {timeout}s")

    async def send_task_with_retry(
        self, task_type: str, payload: dict, timeout: int = 30
    ) -> dict:
        last_error = None

        for attempt in range(1, MAX_RETRIES + 1):
            try:
                logger.info("attempt %d/%d for task type %s", attempt, MAX_RETRIES, task_type)
                result = await self.send_task(task_type, payload, timeout)
                logger.info("task type %s succeeded on attempt %d", task_type, attempt)
                return result
            except Exception as e:
                last_error = e
                logger.error("attempt %d failed: %s", attempt, e)
                if attempt < MAX_RETRIES:
                    await asyncio.sleep(RETRY_DELAY)

        logger.error("task type %s failed after %d attempts", task_type, MAX_RETRIES)
        raise last_error

    async def close(self):
        if self.nc:
            await self.nc.close()
            logger.info("orchestrator disconnected")