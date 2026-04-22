<script>
  // import logo from "./assets/images/logo-universal.png";
  import "carbon-components-svelte/css/white.css";
  import { ContentSwitcher, Switch } from "carbon-components-svelte";
  import { Run } from "../wailsjs/go/main/App.js";
  import SplitPane from "./components/SplitPane.svelte";
  import Head from "./Head.svelte";
  import Request from "./Request.svelte";
  import Response from "./Response.svelte";
  import {
    executeAllAssertions,
    saveAssertions,
    loadAssertions,
  } from "./utils/assertionEngine.js";

  let method;
  let url = "";
  let bodyContent;
  let result = "";
  let contentType = "application/none";
  let btnValue = "Send";
  let responseStatus;
  let time;
  let responseContentType;
  let responseHeaders;
  let headers;
  let args = "";
  let params = [{ id: 0, key: "", value: "" }];
  let isLoading = false;
  let isError = false;
  let errMsg = "";

  let assertions = [];
  let assertionResults = [];
  let assertionSummary = null;
  let currentResponse = null;

  $: {
    let s = "";
    for (const v of params) {
      if (v.key != "") {
        if (s == "") {
          s += "?" + v.key + "=" + v.value;
        } else {
          s += "&" + v.key + "=" + v.value;
        }
      }
    }
    args = s;
  }

  $: {
    if (url && url.trim() !== "") {
      const baseUrl = getBaseUrl(url);
      const savedAssertions = loadAssertions(baseUrl);
      if (savedAssertions.length > 0 && assertions.length === 0) {
        assertions = savedAssertions;
      }
    }
  }

  $: {
    if (url && url.trim() !== "") {
      const baseUrl = getBaseUrl(url);
      saveAssertions(baseUrl, assertions);
    }
  }

  function getBaseUrl(fullUrl) {
    try {
      const urlObj = new URL(fullUrl);
      return `${urlObj.protocol}//${urlObj.host}${urlObj.pathname}`;
    } catch {
      return fullUrl.split("?")[0];
    }
  }

  function updateArgs() {
    url = url.split("?")[0] + args;
  }

  function run() {
    if (method.length == 0 || url.length == 0) {
      return;
    }
    isLoading = true;
    isError = false;
    btnValue = "Sending";
    result = "";
    assertionResults = [];
    assertionSummary = null;
    let start = new Date().getTime();
    Run(method, url, bodyContent, contentType, headers)
      .then((res) => {
        let end = new Date().getTime();
        time = end - start + "ms";
        isLoading = false;
        btnValue = "Send";
        responseStatus = res.httpStatus;
        responseContentType = res.contentType;
        responseHeaders = res.headers;
        currentResponse = res;
        result = res.bodyContent;

        runAssertions(res);
      })
      .catch((e) => {
        isLoading = false;
        isError = true;
        btnValue = "Send";
        console.log(e);
        errMsg = e.toString();
        assertionResults = [];
        assertionSummary = null;
      });
  }

  function runAssertions(response) {
    if (assertions.length === 0) {
      assertionResults = [];
      assertionSummary = null;
      return;
    }

    const { results, allPassed, passedCount, failedCount, totalCount } =
      executeAllAssertions(assertions, response);

    assertionResults = results;
    assertionSummary = {
      allPassed,
      passedCount,
      failedCount,
      totalCount,
    };
  }

  let options = ["Params", "Headers", "Body", "Assertions"];
  let selectIndex = 0;
</script>

<main
  style="position: absolute; margin-left: 1%; margin-right:20px;height:98%; min-width:98%"
>
  <Head on:click={run} bind:theMethod={method} {btnValue} bind:url />
  <ContentSwitcher
    style="min-width:300px; max-width:600px; font-size: 15px;height:35px;"
    size="sm"
    bind:selectedIndex={selectIndex}
  >
    {#each options as op}
      <Switch text={op} />
    {/each}
  </ContentSwitcher>

  <SplitPane pos={50} fixed={false} min={40} max={60} buffer={100}>
    <Request
      slot="a"
      on:click={updateArgs}
      bind:bodyContent
      bind:contentType
      bind:headers
      bind:params
      bind:selectIndex
      bind:assertions
      bind:assertionResults
      responseData={currentResponse}
    />
    <Response
      slot="b"
      bind:result
      {responseStatus}
      {time}
      {responseHeaders}
      {responseContentType}
      {isLoading}
      {isError}
      {errMsg}
      {assertionSummary}
      {assertionResults}
    />
  </SplitPane>
</main>

<style>
</style>
