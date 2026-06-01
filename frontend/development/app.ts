import "unpoly";
import { BarChart, MapChart } from "echarts/charts";
import {
    GridComponent,
    LegendComponent,
    TooltipComponent,
    VisualMapComponent,
} from "echarts/components";
import * as echarts from "echarts/core";
import { SVGRenderer } from "echarts/renderers";

echarts.use([
    BarChart,
    GridComponent,
    LegendComponent,
    MapChart,
    SVGRenderer,
    TooltipComponent,
    VisualMapComponent,
]);

type AgeSexResponse = {
    filters: {
        country: string;
        sex: string;
        age: string;
    };
    country: string;
    ages: Array<{
        age: string;
        label: string;
        start: number;
        female: number;
        male: number;
        total: number;
    }>;
};

type SummaryResponse = {
    selected_total: number;
    sex_split: Array<{
        sex: string;
        label: string;
        population: number;
    }>;
};

type DistrictsResponse = {
    districts: Array<{
        zone_id: number;
        name: string;
        parent: string;
        population: number;
    }>;
};

type DashboardState = {
    ready: boolean;
    country: string;
    sex: string;
    age: string;
};

const up = (globalThis as any).up;
if (up?.network?.config) {
    up.network.config.timeout = 1000 * 60 * 10;
}

document.addEventListener("DOMContentLoaded", boot);
document.addEventListener("up:fragment:inserted", boot);

function boot() {
    wireFilters();
    const state = readState();
    if (!state.ready) return;
    void renderDashboard(state);
}

function wireFilters() {
    document.querySelectorAll<HTMLFormElement>("[data-filter-form]").forEach(
        (form) => {
            if (form.dataset.bound === "true") return;
            form.dataset.bound = "true";
            form.addEventListener("change", () => form.requestSubmit());
        },
    );
}

function readState(): DashboardState {
    const fragment = document.querySelector<HTMLElement>(
        "[data-dashboard-fragment]",
    );
    return {
        ready: fragment?.dataset.ready === "true",
        country: fragment?.dataset.country ?? "KEN",
        sex: fragment?.dataset.sex ?? "t",
        age: fragment?.dataset.age ?? "all",
    };
}

async function renderDashboard(state: DashboardState) {
    const params = new URLSearchParams({
        country: state.country,
        sex: state.sex,
        age: state.age,
    });
    const [ageSex, summary, districts] = await Promise.all([
        getJSON<AgeSexResponse>(`/api/age-sex?${params.toString()}`),
        getJSON<SummaryResponse>(`/api/summary?${params.toString()}`),
        getJSON<DistrictsResponse>(`/api/districts?${params.toString()}`),
    ]);
    renderAgeSex(ageSex, state);
    renderAgeDistribution(ageSex, state);
    renderSexSplit(summary);
    await renderDistrictMap(state, districts);
}

async function getJSON<T>(url: string): Promise<T> {
    const response = await fetch(url, {
        headers: { "Accept": "application/json" },
    });
    if (!response.ok) {
        throw new Error(`${url}: ${response.status}`);
    }
    return await response.json() as T;
}

function chart(id: string): echarts.ECharts | null {
    const element = document.getElementById(id);
    if (!element) return null;
    const existing = echarts.getInstanceByDom(element);
    if (existing) existing.dispose();
    const instance = echarts.init(element, undefined, { renderer: "svg" });
    const resize = () => instance.resize();
    new ResizeObserver(resize).observe(element);
    return instance;
}

function renderAgeSex(response: AgeSexResponse, state: DashboardState) {
    const instance = chart("age-sex-chart");
    if (!instance) return;
    const labels = response.ages.map((age) => age.label);
    const totalSelected = state.sex === "t";
    const series = totalSelected
        ? [
            {
                name: "Female",
                type: "bar",
                stack: "population",
                data: response.ages.map((age) => -age.female),
            },
            {
                name: "Male",
                type: "bar",
                stack: "population",
                data: response.ages.map((age) => age.male),
            },
        ]
        : [{
            name: sexLabel(state.sex),
            type: "bar",
            data: response.ages.map((age) =>
                selectedPopulation(age, state.sex)
            ),
        }];
    instance.setOption({
        color: ["#2f5f9f", "#a15c16"],
        tooltip: {
            trigger: "axis",
            valueFormatter: (value: number) => compact(Math.abs(value)),
        },
        legend: { top: 0, show: true },
        grid: { top: 36, left: 52, right: 24, bottom: 28, containLabel: true },
        xAxis: {
            type: "value",
            axisLabel: {
                formatter: (value: number) => compact(Math.abs(value)),
            },
        },
        yAxis: {
            type: "category",
            data: labels,
            inverse: true,
            axisLabel: { fontSize: 11 },
        },
        series,
    });
}

function renderAgeDistribution(
    response: AgeSexResponse,
    state: DashboardState,
) {
    const instance = chart("age-chart");
    if (!instance) return;
    instance.setOption({
        color: ["#176b53"],
        tooltip: {
            trigger: "axis",
            valueFormatter: (value: number) => compact(value),
        },
        grid: { top: 12, left: 46, right: 12, bottom: 48, containLabel: true },
        xAxis: {
            type: "category",
            data: response.ages.map((age) => age.label),
            axisLabel: { rotate: 45, fontSize: 10 },
        },
        yAxis: {
            type: "value",
            axisLabel: { formatter: compact },
        },
        series: [{
            name: sexLabel(state.sex),
            type: "bar",
            data: response.ages.map((age) =>
                selectedPopulation(age, state.sex)
            ),
        }],
    });
}

function renderSexSplit(summary: SummaryResponse) {
    const instance = chart("sex-chart");
    if (!instance) return;
    instance.setOption({
        color: ["#a15c16", "#2f5f9f"],
        tooltip: {
            trigger: "item",
            valueFormatter: (value: number) => compact(value),
        },
        grid: { left: 16, right: 16, bottom: 16, top: 16 },
        xAxis: {
            type: "value",
            axisLabel: { formatter: compact },
        },
        yAxis: {
            type: "category",
            data: summary.sex_split.map((item) => item.label),
        },
        series: [{
            name: "Population",
            type: "bar",
            data: summary.sex_split.map((item) => item.population),
        }],
    });
}

async function renderDistrictMap(
    state: DashboardState,
    response: DistrictsResponse,
) {
    const instance = chart("district-map");
    if (!instance) return;
    const mapName = state.country.toLowerCase();
    const geoJSON = await getJSON(`/assets/maps/${mapName}.geojson`);
    echarts.registerMap(mapName, geoJSON as any);
    const values = response.districts.map((district) => district.population);
    const max = Math.max(...values, 1);
    instance.setOption({
        tooltip: {
            trigger: "item",
            formatter: (params: any) => {
                const value = Number(params.value ?? 0);
                const name = params.data?.district_name ?? params.name;
                return `${name}<br>${compact(value)} people`;
            },
        },
        visualMap: {
            min: 0,
            max,
            left: 8,
            bottom: 8,
            calculable: false,
            text: ["High", "Low"],
            inRange: { color: ["#edf5ef", "#7db79f", "#176b53"] },
        },
        series: [{
            type: "map",
            map: mapName,
            nameProperty: "zone_key",
            roam: true,
            emphasis: { label: { show: false } },
            data: response.districts.map((district) => ({
                name: String(district.zone_id),
                value: district.population,
                district_name: district.name,
            })),
        }],
    });
}

function compact(value: number): string {
    const abs = Math.abs(value);
    if (abs >= 1_000_000) return `${(value / 1_000_000).toFixed(1)}m`;
    if (abs >= 1_000) return `${(value / 1_000).toFixed(1)}k`;
    return value.toFixed(0);
}

function selectedPopulation(
    age: AgeSexResponse["ages"][number],
    sex: string,
): number {
    if (sex === "f") return age.female;
    if (sex === "m") return age.male;
    return age.total;
}

function sexLabel(sex: string): string {
    if (sex === "f") return "Female";
    if (sex === "m") return "Male";
    return "Population";
}
