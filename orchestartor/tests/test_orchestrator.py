import asyncio
import pytest
from unittest.mock import AsyncMock, MagicMock, patch
from orchestrator import Orchestrator


@pytest.fixture
def orchestrator():
    return Orchestrator()


def test_orchestrator_initial_state(orchestrator):
    assert orchestrator.tasks_sent == 0
    assert orchestrator.tasks_completed == 0
    assert orchestrator.pending == {}


@pytest.mark.asyncio
async def test_send_task_increments_tasks_sent(orchestrator):
    orchestrator.nc = AsyncMock()
    orchestrator.nc.publish = AsyncMock()

    async def fake_publish(topic, data):
        task_id = list(orchestrator.pending.keys())[0]
        orchestrator.pending[task_id].set_result({
            "task_id": task_id,
            "success": True,
            "test_cases": [],
            "count": 0
        })

    orchestrator.nc.publish = fake_publish

    result = await orchestrator.send_task(
        "generate",
        {"module_name": "calc", "description": "test", "language": "go"}
    )

    assert orchestrator.tasks_sent == 1
    assert result["success"] is True


@pytest.mark.asyncio
async def test_on_result_completes_future(orchestrator):
    future = asyncio.get_event_loop().create_future()
    orchestrator.pending["task-123"] = future

    msg = MagicMock()
    msg.data = b'{"task_id": "task-123", "success": true}'

    await orchestrator._on_result(msg)

    assert future.done()
    assert orchestrator.tasks_completed == 1
    assert "task-123" not in orchestrator.pending


@pytest.mark.asyncio
async def test_on_result_ignores_unknown_task(orchestrator):
    msg = MagicMock()
    msg.data = b'{"task_id": "unknown-id", "success": true}'

    await orchestrator._on_result(msg)

    assert orchestrator.tasks_completed == 0


@pytest.mark.asyncio
async def test_send_task_timeout(orchestrator):
    orchestrator.nc = AsyncMock()
    orchestrator.nc.publish = AsyncMock()

    with pytest.raises(TimeoutError):
        await orchestrator.send_task(
            "generate",
            {"module_name": "calc", "description": "test", "language": "go"},
            timeout=0.01,
        )