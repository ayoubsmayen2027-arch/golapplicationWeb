
#include <stdio.h>
#include <windows.h>

CRITICAL_SECTION g_critical;

DWORD WINAPI ThreadFunction(LPVOID lpParam)
{
    int id = *(int*)lpParam;

    LARGE_INTEGER frequency, start, end;
    double elapsed;

    QueryPerformanceFrequency(&frequency);

    // Lock
    EnterCriticalSection(&g_critical);

    QueryPerformanceCounter(&start);

    printf("Thread %d: START critical section\n", id);
    int i = 0;
    for (; i < 10; i++)
    {
        printf("Thread %d: Working...\n", id);
        Sleep(100);
    }

    QueryPerformanceCounter(&end);

    // Calculate elapsed time
    elapsed = (double)(end.QuadPart - start.QuadPart)
              / frequency.QuadPart * 1000.0;

    printf("Thread %d: END critical section\n", id);
    printf("Thread %d: Execution time = %.3f ms\n\n",
           id, elapsed);

    // Unlock
    LeaveCriticalSection(&g_critical);

    return 0;
}

int main()
{
    HANDLE t1, t2;

    int id1 = 1, id2 = 2;

    InitializeCriticalSection(&g_critical);

    t1 = CreateThread(NULL, 0, ThreadFunction, &id1, 0, NULL);
    t2 = CreateThread(NULL, 0, ThreadFunction, &id2, 0, NULL);

    WaitForSingleObject(t1, INFINITE);
    WaitForSingleObject(t2, INFINITE);

    CloseHandle(t1);
    CloseHandle(t2);

    DeleteCriticalSection(&g_critical);

    return 0;
}
