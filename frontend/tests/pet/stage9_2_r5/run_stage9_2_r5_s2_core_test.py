import asyncio
import sys
sys.dont_write_bytecode = True
from r5_core_common import run_core

if __name__ == '__main__':
    asyncio.run(run_core('STAGE9_2_R5_S2', 'stage9_2_r5_s2_core_test.js', 'stage9_2_r5_s2_core_result.json', 9541))
