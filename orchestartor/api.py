import asyncio
import logging
from contextlib import asynccontextmanager

from fastapi import FastAPI, HTTPException
from pydantic import BaseModel

from orchestrator import Orchestrator

logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s [%(levelname)s] %(message)s",
    handlers=[
        logging.StreamHandler(),
        logging.FileHandler("api.log"),
    ],
)
logger = logging.getLogger(__name__)

orchestrator = Orchestrator()


@asynccontextmanager
async def lifespan(app: FastAPI):
    await orchestrator.connect()
    logger.info("API started")
    yield
    await orchestrator.close()
    logger.info("API stopped")


app = FastAPI(title="Test Automation MAS API", lifespan=lifespan)


class GenerateRequest(BaseModel):
    module_name: str
    description: str
    language: str = "go"


class GenerateResponse(BaseModel):
    task_id: str
    success: bool
    test_cases: list[str] = []
    count: int = 0
    error: str = ""


@app.get("/health")
async def health():
    return {
        "status": "ok",
        "tasks_sent": orchestrator.tasks_sent,
        "tasks_completed": orchestrator.tasks_completed,
    }


@app.post("/tasks/generate", response_model=GenerateResponse)
async def generate_tests(request: GenerateRequest):
    try:
        result = await orchestrator.send_task_with_retry(
            task_type="generate",
            payload={
                "module_name": request.module_name,
                "description": request.description,
                "language": request.language,
            },
        )
        return GenerateResponse(
            task_id=result.get("task_id", ""),
            success=result.get("success", False),
            test_cases=result.get("test_cases", []),
            count=result.get("count", 0),
            error=result.get("error", ""),
        )
    except TimeoutError as e:
        logger.error("timeout: %s", e)
        raise HTTPException(status_code=504, detail=str(e))
    except Exception as e:
        logger.error("error: %s", e)
        raise HTTPException(status_code=500, detail=str(e))